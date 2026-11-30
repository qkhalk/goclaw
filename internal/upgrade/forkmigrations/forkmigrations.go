// Package forkmigrations owns the fork's half of the PostgreSQL migration ledger.
//
// Upstream and this fork number their migrations in the same range, but they are
// different migrations: upstream 097 is channel_message_archive while the fork's
// 097 was agent_runs, and the fork's own chain continues past upstream's last
// number. Sharing one schema_migrations table therefore cannot work — adding the
// upstream files next to the fork's would produce two migrations at the same
// version, which golang-migrate rejects outright.
//
// The split keeps upstream's numbering untouched in migrations/*.sql and their
// default schema_migrations table, and records the fork's chain in
// migrations/fork/*.sql against fork_schema_migrations. The fork chain is
// numbered 1..Version and is applied after the upstream chain, which is safe
// because the fork's first migration was written against upstream 096 and every
// earlier dependency is part of the upstream chain.
package forkmigrations

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

const (
	// Table is the golang-migrate ledger holding the fork migration version.
	// The upstream chain keeps golang-migrate's default schema_migrations table.
	Table = "fork_schema_migrations"

	// Dir is the migrations subdirectory holding the fork chain.
	Dir = "fork"

	// Version is the fork ledger version this binary requires: the highest
	// number in migrations/fork.
	Version uint = 31

	// UpstreamVersion is the upstream ledger version this binary requires: the
	// highest number in migrations.
	UpstreamVersion uint = 99

	// LastSharedVersion is the highest version the two chains genuinely share.
	// Everything up to and including it is byte-identical to upstream, so a
	// database at or below this version needs no conversion.
	LastSharedVersion uint = 96

	// LegacyVersion is the highest version of the pre-split ledger, where the
	// fork's migrations occupied 097..128 of the same number range.
	LegacyVersion uint = 128
)

// OpenUpstream opens the upstream chain: migrations/*.sql against schema_migrations.
func OpenUpstream(dsn, migrationsDir string) (*migrate.Migrate, error) {
	src, err := newSource(migrationsDir)
	if err != nil {
		return nil, err
	}
	m, err := migrate.NewWithSourceInstance("iofs", src, dsn)
	if err != nil {
		return nil, fmt.Errorf("open upstream migrations: %w", err)
	}
	return m, nil
}

// OpenFork opens the fork chain: migrations/fork/*.sql against fork_schema_migrations.
func OpenFork(dsn, migrationsDir string) (*migrate.Migrate, error) {
	src, err := newSource(filepath.Join(migrationsDir, Dir))
	if err != nil {
		return nil, err
	}
	ledgerDSN, err := withLedgerTable(dsn, Table)
	if err != nil {
		return nil, err
	}
	m, err := migrate.NewWithSourceInstance("iofs", src, ledgerDSN)
	if err != nil {
		return nil, fmt.Errorf("open fork migrations: %w", err)
	}
	return m, nil
}

// Up applies the upstream chain, then the fork chain.
//
// The order is required, not cosmetic: the fork chain was written against the
// upstream schema as it stood at LastSharedVersion, so it must run on top of a
// fully migrated upstream schema.
func Up(dsn, migrationsDir string) error {
	upstream, err := OpenUpstream(dsn, migrationsDir)
	if err != nil {
		return err
	}
	upErr := upstream.Up()
	_, _ = upstream.Close()
	if upErr != nil && !errors.Is(upErr, migrate.ErrNoChange) {
		return fmt.Errorf("upstream migrations: %w", upErr)
	}

	fork, err := OpenFork(dsn, migrationsDir)
	if err != nil {
		return err
	}
	forkErr := fork.Up()
	_, _ = fork.Close()
	if forkErr != nil && !errors.Is(forkErr, migrate.ErrNoChange) {
		return fmt.Errorf("fork migrations: %w", forkErr)
	}
	return nil
}

// newSource opens a migrations directory as a golang-migrate source.
//
// It uses an iofs source over os.DirFS rather than a file:// URL because the file
// source driver mis-parses Windows absolute paths ("file:///D:/..." fails with
// "open ." errors), while os.DirFS uses native path handling everywhere.
func newSource(dir string) (source.Driver, error) {
	src, err := iofs.New(os.DirFS(dir), ".")
	if err != nil {
		return nil, fmt.Errorf("open migrations dir %q: %w", dir, err)
	}
	return src, nil
}

// withLedgerTable points a DSN at a non-default golang-migrate ledger.
func withLedgerTable(dsn, table string) (string, error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return "", fmt.Errorf("parse postgres DSN: %w", err)
	}
	if u.Scheme == "" {
		return "", fmt.Errorf("postgres DSN must be a URL (got %q)", dsn)
	}
	q := u.Query()
	q.Set("x-migrations-table", table)
	u.RawQuery = q.Encode()
	return u.String(), nil
}
