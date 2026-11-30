package upgrade

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/nextlevelbuilder/goclaw/internal/upgrade/forkmigrations"
)

// SchemaStatus represents the result of a schema compatibility check.
type SchemaStatus struct {
	CurrentVersion  uint
	RequiredVersion uint
	Dirty           bool
	Compatible      bool
	NeedsMigration  bool

	// ForkVersion is the fork ledger version, or 0 when the fork ledger is absent.
	ForkVersion uint
	// RequiredForkVersion is the fork ledger version this binary requires.
	RequiredForkVersion uint
	// NeedsConversion marks a database still using the pre-split single ledger,
	// where fork migrations shared the upstream number range.
	NeedsConversion bool
}

var (
	ErrSchemaOutdated = errors.New("database schema is outdated")
	ErrSchemaDirty    = errors.New("database schema is dirty (failed migration)")
	ErrSchemaAhead    = errors.New("database schema is newer than this binary")
)

// CheckSchema queries both migration ledgers and compares them against the
// versions this binary requires.
func CheckSchema(db *sql.DB) (*SchemaStatus, error) {
	st, err := forkmigrations.ReadState(context.Background(), db)
	if err != nil {
		return &SchemaStatus{
			RequiredVersion:     RequiredSchemaVersion,
			RequiredForkVersion: forkmigrations.Version,
			NeedsMigration:      true,
		}, nil
	}

	s := &SchemaStatus{
		CurrentVersion:      st.UpstreamVersion,
		RequiredVersion:     RequiredSchemaVersion,
		Dirty:               st.UpstreamDirty || st.ForkDirty,
		ForkVersion:         st.ForkVersion,
		RequiredForkVersion: forkmigrations.Version,
	}

	switch {
	case !st.UpstreamPresent:
		// No upstream ledger at all: a fresh database.
		s.NeedsMigration = true
		return s, nil
	case st.UpstreamDirty || st.ForkDirty:
		return s, nil
	case st.NeedsConversion():
		// Past the shared range without a fork ledger, the ledger is either the
		// pre-split one or an upstream-only database that never ran a fork
		// migration. Only the schema can tell them apart.
		started, probeErr := forkmigrations.Started(context.Background(), db)
		if probeErr != nil {
			return s, nil
		}
		if started {
			s.NeedsConversion = true
			return s, nil
		}
		s.NeedsMigration = true
		return s, nil
	case !st.ForkPresent:
		// Upstream ledger only, still inside the shared range: run the fork chain.
		s.NeedsMigration = true
		return s, nil
	}

	switch {
	case s.CurrentVersion == s.RequiredVersion && s.ForkVersion == s.RequiredForkVersion:
		s.Compatible = true
	case s.CurrentVersion < s.RequiredVersion || s.ForkVersion < s.RequiredForkVersion:
		s.NeedsMigration = true
	}
	// Otherwise a ledger is ahead of this binary — it is too old to run.
	return s, nil
}

// FormatError returns a user-friendly error message for the given status.
func FormatError(s *SchemaStatus) string {
	if s.Dirty {
		return fmt.Sprintf(
			"Database schema is in a dirty state (version %d).\n"+
				"This usually means a migration failed partway.\n\n"+
				"  Fix:  ./goclaw migrate force %d\n"+
				"  Then: ./goclaw upgrade\n",
			s.CurrentVersion, s.CurrentVersion-1,
		)
	}
	if s.NeedsConversion {
		return fmt.Sprintf(
			"Database uses the pre-5.1.0 migration ledger (version %d), where fork\n"+
				"migrations shared upstream's number range and cannot be told apart.\n\n"+
				"  Run:  ./goclaw upgrade\n\n"+
				"  The upgrade writes a backup first, then rewrites the ledger in one\n"+
				"  transaction. Do not run it with a pre-5.1.0 binary.\n",
			s.CurrentVersion,
		)
	}
	if s.CurrentVersion > s.RequiredVersion || s.ForkVersion > s.RequiredForkVersion {
		return fmt.Sprintf(
			"Database schema (v%d, fork v%d) is newer than this binary (requires v%d, fork v%d).\n"+
				"You may be running an older version of goclaw.\n\n"+
				"  Fix: upgrade your goclaw binary to the latest version.\n",
			s.CurrentVersion, s.ForkVersion, s.RequiredVersion, s.RequiredForkVersion,
		)
	}
	return fmt.Sprintf(
		"Database schema is outdated: current v%d, required v%d.\n\n"+
			"  Run:  ./goclaw upgrade\n"+
			"  Or:   ./goclaw migrate up   (SQL-only, no data hooks)\n\n"+
			"  Docker/CI: set GOCLAW_AUTO_UPGRADE=true to upgrade automatically on startup.\n",
		s.CurrentVersion, s.RequiredVersion,
	)
}
