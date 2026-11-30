//go:build integration

package integration

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/nextlevelbuilder/goclaw/internal/upgrade/forkmigrations"
)

// migrationsDir is the repository migrations directory, relative to this package.
const migrationsDir = "../../migrations"

// scratchDB creates an empty database from TEST_DATABASE_URL and drops it when the
// test ends. Ledger conversion rewrites the migration tables, so it must not run
// against the database other integration tests share.
func scratchDB(t *testing.T) (dsn string, admin *sql.DB) {
	t.Helper()

	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		base = defaultTestDSN
	}
	admin, err := sql.Open("pgx", base)
	if err != nil {
		t.Skipf("test PG not available: %v", err)
	}
	if err := admin.Ping(); err != nil {
		_ = admin.Close()
		t.Skipf("test PG not available: %v", err)
	}

	suffix := make([]byte, 6)
	if _, err := rand.Read(suffix); err != nil {
		t.Fatalf("rand: %v", err)
	}
	name := "goclaw_ledger_" + hex.EncodeToString(suffix)
	if _, err := admin.Exec("CREATE DATABASE " + name); err != nil {
		_ = admin.Close()
		t.Fatalf("create scratch database: %v", err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec("DROP DATABASE IF EXISTS " + name + " WITH (FORCE)")
		_ = admin.Close()
	})

	u, err := url.Parse(base)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	u.Path = "/" + name
	return u.String(), admin
}

func readLedger(t *testing.T, dsn string) (upstream, fork uint, hasFork bool) {
	t.Helper()
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	st, err := forkmigrations.ReadState(context.Background(), db)
	if err != nil {
		t.Fatalf("read ledger state: %v", err)
	}
	return st.UpstreamVersion, st.ForkVersion, st.ForkPresent
}

func scalarInt(t *testing.T, db *sql.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := db.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatalf("query %q: %v", query, err)
	}
	return n
}

// TestForkLedgerFreshInstall covers a brand-new database: upstream chain then fork
// chain, and a second run is a no-op.
func TestForkLedgerFreshInstall(t *testing.T) {
	dsn, _ := scratchDB(t)

	if err := forkmigrations.Up(dsn, migrationsDir); err != nil {
		t.Fatalf("Up: %v", err)
	}
	upstream, fork, hasFork := readLedger(t, dsn)
	if upstream != forkmigrations.UpstreamVersion {
		t.Fatalf("upstream ledger = %d, want %d", upstream, forkmigrations.UpstreamVersion)
	}
	if !hasFork || fork != forkmigrations.Version {
		t.Fatalf("fork ledger = %d (present %v), want %d", fork, hasFork, forkmigrations.Version)
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	for _, table := range []string{"agent_runs", "artifacts", "missions", "vault_document_chunks"} {
		if got := scalarInt(t, db, "SELECT count(*) FROM information_schema.tables WHERE table_name = $1", table); got != 1 {
			t.Fatalf("table %q missing after fresh install", table)
		}
	}
	// Upstream 099 must have added the provenance column.
	if got := scalarInt(t, db,
		"SELECT count(*) FROM information_schema.columns WHERE table_name = 'vault_documents' AND column_name = 'orphaned_from_id'"); got != 1 {
		t.Fatal("vault_documents.orphaned_from_id missing")
	}

	if err := forkmigrations.Up(dsn, migrationsDir); err != nil {
		t.Fatalf("Up (second run): %v", err)
	}
	if upstream, fork, _ := readLedger(t, dsn); upstream != forkmigrations.UpstreamVersion || fork != forkmigrations.Version {
		t.Fatalf("second run changed ledgers to %d/%d", upstream, fork)
	}
}

// TestForkLedgerConversion covers the upgrade path from the pre-split ledger: the
// database already has every table, but the ledgers still describe the interleaved
// numbering.
func TestForkLedgerConversion(t *testing.T) {
	dsn, _ := scratchDB(t)
	if err := forkmigrations.Up(dsn, migrationsDir); err != nil {
		t.Fatalf("Up: %v", err)
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()

	// A tenant plus a fork-owned row that must survive the ledger rewrite.
	tenantID := "0193a5b0-7000-7000-8000-00000000beef"
	if _, err := db.Exec("INSERT INTO tenants (id, name, slug, status) VALUES ($1, 'keep', 'keep', 'active')", tenantID); err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	missionID := "0193a5b0-7000-7000-8000-00000000beef"
	if _, err := db.Exec("INSERT INTO missions (id, tenant_id, name) VALUES ($1, $2, 'keep me')", missionID, tenantID); err != nil {
		t.Fatalf("seed mission: %v", err)
	}

	// Rewind to the pre-split layout: one ledger at 128, no fork ledger.
	if _, err := db.Exec("DROP TABLE fork_schema_migrations"); err != nil {
		t.Fatalf("drop fork ledger: %v", err)
	}
	if _, err := db.Exec("UPDATE schema_migrations SET version = $1", forkmigrations.LegacyVersion); err != nil {
		t.Fatalf("rewind ledger: %v", err)
	}

	backupPath := filepath.Join(t.TempDir(), "pre-fork-ledger.sql")
	converted, err := forkmigrations.Convert(context.Background(), dsn, migrationsDir, forkmigrations.ConvertOptions{
		BackupPath:   backupPath,
		DumpDatabase: stubDump,
	})
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	if !converted {
		t.Fatal("Convert reported no conversion")
	}

	upstream, fork, hasFork := readLedger(t, dsn)
	if upstream != forkmigrations.UpstreamVersion {
		t.Fatalf("upstream ledger = %d, want %d", upstream, forkmigrations.UpstreamVersion)
	}
	if !hasFork || fork != forkmigrations.Version {
		t.Fatalf("fork ledger = %d (present %v), want %d", fork, hasFork, forkmigrations.Version)
	}

	var name string
	if err := db.QueryRow("SELECT name FROM missions WHERE id = $1", missionID).Scan(&name); err != nil {
		t.Fatalf("read mission: %v", err)
	}
	if name != "keep me" {
		t.Fatalf("mission name = %q, want %q", name, "keep me")
	}

	// Converting again is a no-op.
	again, err := forkmigrations.Convert(context.Background(), dsn, migrationsDir, forkmigrations.ConvertOptions{
		BackupPath:   backupPath,
		DumpDatabase: stubDump,
	})
	if err != nil {
		t.Fatalf("Convert (second run): %v", err)
	}
	if again {
		t.Fatal("second Convert reported a conversion")
	}
}

// stubDump stands in for an injected pg_dump: the conversion only needs the write
// to succeed.
func stubDump(_ context.Context, w io.Writer) error {
	_, err := w.Write([]byte("-- pre-conversion backup\n"))
	return err
}

// TestForkLedgerConversionRequiresBackup proves a conversion cannot proceed without
// a dump, because there is no in-place rollback.
func TestForkLedgerConversionRequiresBackup(t *testing.T) {
	dsn, _ := scratchDB(t)
	if err := forkmigrations.Up(dsn, migrationsDir); err != nil {
		t.Fatalf("Up: %v", err)
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	if _, err := db.Exec("DROP TABLE fork_schema_migrations"); err != nil {
		t.Fatalf("drop fork ledger: %v", err)
	}
	if _, err := db.Exec("UPDATE schema_migrations SET version = $1", forkmigrations.LegacyVersion); err != nil {
		t.Fatalf("rewind ledger: %v", err)
	}

	_, err = forkmigrations.Convert(context.Background(), dsn, migrationsDir, forkmigrations.ConvertOptions{})
	if err == nil {
		t.Fatal("Convert without a backup path succeeded, want an error")
	}

	upstream, _, hasFork := readLedger(t, dsn)
	if hasFork {
		t.Fatal("failed conversion created the fork ledger")
	}
	if upstream != forkmigrations.LegacyVersion {
		t.Fatalf("failed conversion changed the upstream ledger to %d", upstream)
	}
}

// TestForkLedgerConversionRefusesInconsistentDatabase proves the precheck stops a
// conversion that would stamp migrations which never ran.
func TestForkLedgerConversionRefusesInconsistentDatabase(t *testing.T) {
	dsn, _ := scratchDB(t)
	if err := forkmigrations.Up(dsn, migrationsDir); err != nil {
		t.Fatalf("Up: %v", err)
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec("DROP TABLE cloud_accounts CASCADE"); err != nil {
		t.Fatalf("drop cloud_accounts: %v", err)
	}
	if _, err := db.Exec("DROP TABLE fork_schema_migrations"); err != nil {
		t.Fatalf("drop fork ledger: %v", err)
	}
	if _, err := db.Exec("UPDATE schema_migrations SET version = $1", forkmigrations.LegacyVersion); err != nil {
		t.Fatalf("rewind ledger: %v", err)
	}

	_, err = forkmigrations.Convert(context.Background(), dsn, migrationsDir, forkmigrations.ConvertOptions{
		BackupPath:   filepath.Join(t.TempDir(), "backup.sql"),
		DumpDatabase: stubDump,
	})
	if err == nil {
		t.Fatal("Convert succeeded with a missing fork table, want a precheck error")
	}
	if _, _, hasFork := readLedger(t, dsn); hasFork {
		t.Fatal("failed precheck created the fork ledger")
	}
}

// TestForkLedgerIgnoresUpstreamOnlyDatabase proves a database migrated by an
// upstream binary is not stamped with fork versions it never reached.
func TestForkLedgerIgnoresUpstreamOnlyDatabase(t *testing.T) {
	dsn, _ := scratchDB(t)
	if err := forkmigrations.Up(dsn, migrationsDir); err != nil {
		t.Fatalf("Up: %v", err)
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()

	// An upstream-only database has no fork first migration.
	if _, err := db.Exec("DROP TABLE agent_runs CASCADE"); err != nil {
		t.Fatalf("drop agent_runs: %v", err)
	}
	if _, err := db.Exec("DROP TABLE fork_schema_migrations"); err != nil {
		t.Fatalf("drop fork ledger: %v", err)
	}
	if _, err := db.Exec("UPDATE schema_migrations SET version = $1", forkmigrations.UpstreamVersion); err != nil {
		t.Fatalf("rewind ledger: %v", err)
	}

	converted, err := forkmigrations.Convert(context.Background(), dsn, migrationsDir, forkmigrations.ConvertOptions{
		BackupPath:   filepath.Join(t.TempDir(), "backup.sql"),
		DumpDatabase: stubDump,
	})
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	if converted {
		t.Fatal("upstream-only database was converted")
	}
	if upstream, _, hasFork := readLedger(t, dsn); hasFork || upstream != forkmigrations.UpstreamVersion {
		t.Fatalf("unexpected ledger state after no-op convert: upstream=%d hasFork=%v", upstream, hasFork)
	}
}
