package forkmigrations

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
)

// State is the migration ledger pair as found in a database.
type State struct {
	UpstreamPresent bool
	UpstreamVersion uint
	UpstreamDirty   bool
	ForkPresent     bool
	ForkVersion     uint
	ForkDirty       bool
}

// ReadState inspects both ledgers. A missing table is reported as absent rather
// than as an error, because a fresh database has neither.
func ReadState(ctx context.Context, db *sql.DB) (State, error) {
	var st State

	err := db.QueryRowContext(ctx,
		"SELECT version, dirty FROM schema_migrations LIMIT 1").Scan(&st.UpstreamVersion, &st.UpstreamDirty)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		st.UpstreamPresent = true
	case err != nil:
		if !isUndefinedTable(err) {
			return st, fmt.Errorf("read schema_migrations: %w", err)
		}
	default:
		st.UpstreamPresent = true
	}

	err = db.QueryRowContext(ctx,
		"SELECT version, dirty FROM "+Table+" LIMIT 1").Scan(&st.ForkVersion, &st.ForkDirty)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		st.ForkPresent = true
	case err != nil:
		if !isUndefinedTable(err) {
			return st, fmt.Errorf("read %s: %w", Table, err)
		}
	default:
		st.ForkPresent = true
	}
	return st, nil
}

func isUndefinedTable(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "42P01"
	}
	return false
}

// PlanConversion maps a pre-split ledger version onto the split ledgers.
//
// In the pre-split numbering the two chains interleaved: fork migrations occupied
// 097 (agent_runs), 099 (artifacts) and 100..128, while 098 was
// channel_message_archive — the same file upstream ships as 097. Upstream's own
// 098 and 099 (the two vault migrations) were never applied by a fork binary.
//
//	legacy <= 96      both chains are identical            -> (legacy, 0)
//	legacy == 97      agent_runs only                      -> (96, 1)
//	legacy == 98      + channel_message_archive            -> (97, 1)
//	legacy >= 99      + vault 098/099 and fork 099..128    -> (99, legacy-97)
func PlanConversion(legacy uint) (upstream, fork uint) {
	switch {
	case legacy <= LastSharedVersion:
		return legacy, 0
	case legacy == LastSharedVersion + 1:
		return LastSharedVersion, 1
	case legacy == LastSharedVersion + 2:
		return LastSharedVersion + 1, 1
	default:
		fork = legacy - (LastSharedVersion + 1)
		if fork > Version {
			fork = Version
		}
		return UpstreamVersion, fork
	}
}

// NeedsConversion reports whether a database may still use the pre-split ledger.
//
// It is deliberately conservative: a database at an upstream version past the shared
// range without a fork ledger is either a legacy fork database or an upstream-only
// one, and only the schema can tell them apart. Convert resolves that with a table
// probe before touching anything.
func (s State) NeedsConversion() bool {
	return !s.ForkPresent && s.UpstreamPresent && s.UpstreamVersion > LastSharedVersion
}

// ConvertOptions configures a legacy conversion.
type ConvertOptions struct {
	// BackupPath is where the pre-conversion dump is written. A conversion
	// rewrites the ledger and cannot be undone in place, so the dump is the only
	// recovery path and a failure to write it aborts the conversion.
	BackupPath string

	// DumpDatabase writes a plain-SQL dump of the database to the writer. It is
	// injected rather than imported so this package does not depend on
	// internal/backup, which itself depends on internal/upgrade.
	DumpDatabase func(ctx context.Context, w io.Writer) error

	// SkipBackup waives the dump. Only set it for deployments whose database is
	// snapshotted outside goclaw, such as a container volume backup — the
	// conversion has no in-place rollback.
	SkipBackup bool

	// Log receives progress. Nil discards it.
	Log *slog.Logger
}

// Started reports whether the fork chain has begun, using its first migration's
// table as the marker.
//
// Version numbers alone cannot answer this: a database migrated by an upstream
// binary reaches the same 097..099 as one migrated by the fork, because the two
// chains used the same numbers for different migrations.
func Started(ctx context.Context, db *sql.DB) (bool, error) {
	var exists bool
	err := db.QueryRowContext(ctx, `SELECT to_regclass('public.agent_runs') IS NOT NULL`).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("probe agent_runs: %w", err)
	}
	return exists, nil
}

// Convert rewrites a pre-split ledger onto the split layout in one transaction.
//
// It is a no-op when the database already has a fork ledger or is fresh, so it is
// safe to call on every startup. The returned bool reports whether the database
// was converted by this call.
func Convert(ctx context.Context, dsn, migrationsDir string, opts ConvertOptions) (bool, error) {
	log := opts.Log
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}

	db, err := openConversionDB(dsn)
	if err != nil {
		return false, err
	}
	defer db.Close()

	st, err := ReadState(ctx, db)
	if err != nil {
		return false, err
	}
	if !st.NeedsConversion() {
		return false, nil
	}
	if st.UpstreamDirty {
		return false, fmt.Errorf("schema_migrations is dirty at version %d; resolve it before converting", st.UpstreamVersion)
	}

	// An upstream-only database reaches the same versions without ever running a
	// fork migration, so there is nothing to convert: the fork chain simply starts
	// at its first migration.
	if st.UpstreamVersion <= UpstreamVersion {
		started, err := Started(ctx, db)
		if err != nil {
			return false, err
		}
		if !started {
			return false, nil
		}
	}

	upstreamTarget, forkTarget := PlanConversion(st.UpstreamVersion)

	// Read every migration body before opening the transaction: a missing file
	// must fail the conversion while the database is still untouched.
	currentUpstream := upstreamPosition(st.UpstreamVersion)
	var bodies []migrationBody
	for v := currentUpstream + 1; v <= upstreamTarget; v++ {
		body, err := readMigration(migrationsDir, v)
		if err != nil {
			return false, err
		}
		bodies = append(bodies, body)
	}

	if err := precheck(ctx, db, forkTarget); err != nil {
		return false, err
	}

	if err := ensureBackup(ctx, opts); err != nil {
		return false, err
	}

	log.Info("converting fork migration ledger",
		"legacy_version", st.UpstreamVersion,
		"upstream_version", upstreamTarget,
		"fork_version", forkTarget,
		"migrations_to_apply", len(bodies))

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin conversion: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	for _, body := range bodies {
		if _, err := tx.ExecContext(ctx, body.sql); err != nil {
			return false, fmt.Errorf("apply upstream migration %06d: %w", body.version, err)
		}
	}

	if _, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS `+Table+`
		(version bigint not null primary key, dirty boolean not null)`); err != nil {
		return false, fmt.Errorf("create %s: %w", Table, err)
	}
	if _, err := tx.ExecContext(ctx, `TRUNCATE `+Table); err != nil {
		return false, fmt.Errorf("reset %s: %w", Table, err)
	}
	if forkTarget > 0 {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO `+Table+` (version, dirty) VALUES ($1, false)`, forkTarget); err != nil {
			return false, fmt.Errorf("record fork version: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE schema_migrations SET version = $1, dirty = false`, upstreamTarget); err != nil {
		return false, fmt.Errorf("record upstream version: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit conversion: %w", err)
	}

	log.Info("fork migration ledger converted",
		"upstream_version", upstreamTarget, "fork_version", forkTarget, "backup_written", !opts.SkipBackup)
	return true, nil
}

// upstreamPosition is the upstream migration the legacy ledger really stands at.
func upstreamPosition(legacy uint) uint {
	switch {
	case legacy <= LastSharedVersion:
		return legacy
	case legacy == LastSharedVersion+1:
		// 097 was agent_runs, a fork migration; upstream's 097 was never applied.
		return LastSharedVersion
	default:
		// 098 and later took the fork's numbers, so upstream's last real
		// migration is 097.
		return LastSharedVersion + 1
	}
}

type migrationBody struct {
	version uint
	sql     string
}

// readMigration loads one upstream migration body by version number.
func readMigration(migrationsDir string, version uint) (migrationBody, error) {
	matches, err := filepath.Glob(filepath.Join(migrationsDir, fmt.Sprintf("%06d_*.up.sql", version)))
	if err != nil {
		return migrationBody{}, fmt.Errorf("glob migration %06d: %w", version, err)
	}
	switch len(matches) {
	case 0:
		return migrationBody{}, fmt.Errorf("upstream migration %06d not found in %s", version, migrationsDir)
	case 1:
	default:
		sort.Strings(matches)
		return migrationBody{}, fmt.Errorf("upstream migration %06d is ambiguous: %v", version, matches)
	}
	raw, err := os.ReadFile(matches[0])
	if err != nil {
		return migrationBody{}, fmt.Errorf("read migration %06d: %w", version, err)
	}
	return migrationBody{version: version, sql: string(raw)}, nil
}

// precheck refuses to convert a database whose schema does not match the version
// its ledger claims. Converting such a database would stamp migrations as applied
// that never ran.
func precheck(ctx context.Context, db *sql.DB, forkTarget uint) error {
	required := map[uint][]string{
		1:  {"agent_runs"},
		2:  {"artifacts"},
		21: {"cloud_accounts"},
	}
	for version := uint(1); version <= forkTarget; version++ {
		tables, ok := required[version]
		if !ok {
			continue
		}
		for _, table := range tables {
			var exists bool
			if err := db.QueryRowContext(ctx,
				`SELECT to_regclass($1) IS NOT NULL`, "public."+table).Scan(&exists); err != nil {
				return fmt.Errorf("precheck %s: %w", table, err)
			}
			if !exists {
				return fmt.Errorf("precheck failed: the ledger claims the fork chain reached version %d but table %q is missing", forkTarget, table)
			}
		}
	}
	return nil
}

// ensureBackup writes the pre-conversion dump. The conversion cannot be rolled
// back in place, so a failed dump must stop it.
func ensureBackup(ctx context.Context, opts ConvertOptions) error {
	if opts.SkipBackup {
		return nil
	}
	if opts.BackupPath == "" {
		return errors.New("pre-conversion backup path is empty; refusing to convert")
	}
	if opts.DumpDatabase == nil {
		return errors.New("pre-conversion database dump is not configured; refusing to convert")
	}
	if err := os.MkdirAll(filepath.Dir(opts.BackupPath), 0o755); err != nil {
		return fmt.Errorf("create backup dir: %w", err)
	}
	f, err := os.Create(opts.BackupPath)
	if err != nil {
		return fmt.Errorf("create backup: %w", err)
	}
	defer f.Close()

	if err := opts.DumpDatabase(ctx, f); err != nil {
		_ = os.Remove(opts.BackupPath)
		return fmt.Errorf("pre-conversion backup: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close backup: %w", err)
	}
	return nil
}

// openConversionDB opens the database with the simple query protocol.
//
// Migration bodies contain several statements and PL/pgSQL function bodies, which
// pgx's default extended protocol rejects with "cannot insert multiple commands
// into a prepared statement". golang-migrate sidesteps this by driving lib/pq;
// the conversion executes the same files itself, so it selects the simple
// protocol explicitly instead.
func openConversionDB(dsn string) (*sql.DB, error) {
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse postgres DSN: %w", err)
	}
	cfg.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	db := stdlib.OpenDB(*cfg)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect for conversion: %w", err)
	}
	return db, nil
}
