//go:build sqlite || sqliteonly

package sqlitestore

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
)

// legacyFirstForkPatch is the pre-split patch number where the fork's own SQLite
// chain began. Patches below it came from upstream unchanged.
const legacyFirstForkPatch = 59

// planForkConversion maps a pre-split schema_version onto the split ledgers.
//
// The fork's patches used to share upstream's numbering: 59 was agent_runs, 60 was
// channel_message_archive (identical to upstream's 59), 61 was artifacts and 62..89
// were fork-owned. Upstream now owns 59 (channel_message_archive) and 60 is the last
// upstream patch, so the fork's patches are renumbered 1..30:
//
//	legacy < 59    only upstream patches ran          -> (legacy, 0)
//	legacy == 59   agent_runs                         -> (58, 1)
//	legacy == 60   + channel_message_archive          -> (59, 1)
//	legacy 61..90  + artifacts and later fork patches -> (60, legacy-59)
func planForkConversion(legacy int) (upstream, fork int) {
	switch {
	case legacy < legacyFirstForkPatch:
		return legacy, 0
	case legacy == legacyFirstForkPatch:
		return legacyFirstForkPatch - 1, 1
	case legacy == legacyFirstForkPatch+1:
		return legacyFirstForkPatch, 1
	default:
		fork = legacy - legacyFirstForkPatch
		if fork > ForkSchemaVersion {
			fork = ForkSchemaVersion
		}
		return SchemaVersion, fork
	}
}

// convertForkLedger rewrites a pre-split schema_version onto the split ledgers.
//
// It returns the upstream version the database should continue from. The result is
// a no-op once fork_schema_version holds a row, so it is safe on every startup.
func convertForkLedger(db *sql.DB, current int) (int, error) {
	var forkVersion int
	err := db.QueryRow("SELECT version FROM fork_schema_version LIMIT 1").Scan(&forkVersion)
	switch {
	case err == nil:
		return current, nil
	case !errors.Is(err, sql.ErrNoRows):
		return current, fmt.Errorf("read fork schema version: %w", err)
	}

	// An upstream-only desktop database can sit at the same version numbers without
	// ever having run a fork patch. agent_runs is the fork's first patch, so its
	// presence decides which numbering the ledger is speaking.
	if current >= legacyFirstForkPatch && !tableExists(db, "agent_runs") {
		slog.Info("sqlite: upstream-only schema, starting the fork chain", "version", current)
		return current, nil
	}
	if current < legacyFirstForkPatch {
		return current, nil
	}

	upstream, fork := planForkConversion(current)
	tx, err := db.Begin()
	if err != nil {
		return current, fmt.Errorf("begin ledger conversion: %w", err)
	}
	if _, err := tx.Exec("INSERT INTO fork_schema_version (version) VALUES (?)", fork); err != nil {
		_ = tx.Rollback()
		return current, fmt.Errorf("record fork schema version: %w", err)
	}
	if _, err := tx.Exec("UPDATE schema_version SET version = ?", upstream); err != nil {
		_ = tx.Rollback()
		return current, fmt.Errorf("record upstream schema version: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return current, fmt.Errorf("commit ledger conversion: %w", err)
	}

	slog.Info("sqlite: converted fork schema ledger",
		"legacy_version", current, "upstream_version", upstream, "fork_version", fork)
	return upstream, nil
}

// applyForkMigrations walks the fork chain from the stored version up to
// ForkSchemaVersion.
func applyForkMigrations(db *sql.DB) error {
	var current int
	err := db.QueryRow("SELECT version FROM fork_schema_version LIMIT 1").Scan(&current)
	if errors.Is(err, sql.ErrNoRows) {
		current = 0
	} else if err != nil {
		return fmt.Errorf("read fork schema version: %w", err)
	}
	if current >= ForkSchemaVersion {
		return nil
	}

	slog.Info("sqlite: migrating fork schema", "from", current, "to", ForkSchemaVersion)
	for v := current; v < ForkSchemaVersion; v++ {
		patch, ok := forkMigrations[v]
		if !ok {
			return fmt.Errorf("sqlite: missing fork migration for version %d → %d", v, v+1)
		}
		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("begin fork migration v%d: %w", v, err)
		}
		if _, err := tx.Exec(patch); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("apply fork migration v%d: %w", v, err)
		}
		if current == 0 {
			if _, err := tx.Exec("INSERT INTO fork_schema_version (version) VALUES (?)", v+1); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("record fork schema version v%d: %w", v+1, err)
			}
		} else if _, err := tx.Exec("UPDATE fork_schema_version SET version = ?", v+1); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("record fork schema version v%d: %w", v+1, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit fork migration v%d: %w", v, err)
		}
		slog.Info("sqlite: applied fork migration", "version", v+1)
	}
	return nil
}

// tableExists reports whether a table is present in the database.
func tableExists(db *sql.DB, name string) bool {
	var found string
	err := db.QueryRow("SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?", name).Scan(&found)
	return err == nil && found != ""
}
