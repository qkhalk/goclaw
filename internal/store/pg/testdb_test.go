package pg

import (
	"database/sql"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/nextlevelbuilder/goclaw/internal/upgrade/forkmigrations"
)

// openTestDB opens TEST_DATABASE_URL with both migration chains applied and
// skips the calling test when the variable is unset or PG is unreachable.
//
// Both chains matter: migrations/ holds upstream's numbering and migrations/fork/
// holds the fork's own tables (agent_runs, usage_cap_policies, session archive
// columns), so migrating only migrations/ leaves every fork table missing.
func openTestDB(t *testing.T, skipReason string) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skipf("TEST_DATABASE_URL not set; skipping %s", skipReason)
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open DB: %v", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		t.Skipf("PG not reachable: %v", err)
	}

	if err := forkmigrations.Up(dsn, "../../../migrations"); err != nil {
		db.Close()
		t.Fatalf("migrate up: %v", err)
	}

	InitSqlx(db)
	t.Cleanup(func() { db.Close() })
	return db
}
