//go:build sqlite || sqliteonly

package sqlitestore

import (
	"database/sql"
	"testing"
)

func TestPlanForkConversion(t *testing.T) {
	tests := []struct {
		name         string
		legacy       int
		wantUpstream int
		wantFork     int
	}{
		{"shared range", 42, 42, 0},
		{"last shared patch", legacyFirstForkPatch - 1, legacyFirstForkPatch - 1, 0},
		{"agent_runs only", 59, 58, 1},
		{"channel archive applied", 60, 59, 1},
		{"artifacts applied", 61, SchemaVersion, 2},
		{"first fork-only patch", 62, SchemaVersion, 3},
		{"mid chain", 75, SchemaVersion, 16},
		{"last patch", 89, SchemaVersion, 30},
		{"current version", 90, SchemaVersion, ForkSchemaVersion},
		{"beyond current clamps", 95, SchemaVersion, ForkSchemaVersion},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			upstream, fork := planForkConversion(tc.legacy)
			if upstream != tc.wantUpstream || fork != tc.wantFork {
				t.Fatalf("planForkConversion(%d) = (%d, %d), want (%d, %d)",
					tc.legacy, upstream, fork, tc.wantUpstream, tc.wantFork)
			}
		})
	}
}

// TestPlanForkConversionStaysInRange checks every legacy patch number maps onto an
// existing fork patch, so no conversion can stamp a version the chain cannot resume.
func TestPlanForkConversionStaysInRange(t *testing.T) {
	for legacy := 1; legacy <= 120; legacy++ {
		_, fork := planForkConversion(legacy)
		if fork > ForkSchemaVersion {
			t.Fatalf("planForkConversion(%d) produced fork version %d above %d", legacy, fork, ForkSchemaVersion)
		}
		if fork > 0 && forkMigrations[fork] == "" {
			t.Fatalf("planForkConversion(%d) produced fork version %d with no patch", legacy, fork)
		}
	}
}

func readVersion(t *testing.T, db *sql.DB, table string) int {
	t.Helper()
	var v int
	if err := db.QueryRow("SELECT version FROM " + table + " LIMIT 1").Scan(&v); err != nil {
		t.Fatalf("read %s: %v", table, err)
	}
	return v
}

// TestEnsureSchemaRecordsBothLedgers covers the fresh-install path: schema.sql is
// the full schema for both chains, so both ledgers start at their target and no
// patch runs.
func TestEnsureSchemaRecordsBothLedgers(t *testing.T) {
	db := openTestDB(t)
	if err := EnsureSchema(db); err != nil {
		t.Fatalf("EnsureSchema: %v", err)
	}
	if got := readVersion(t, db, "schema_version"); got != SchemaVersion {
		t.Fatalf("schema_version = %d, want %d", got, SchemaVersion)
	}
	if got := readVersion(t, db, "fork_schema_version"); got != ForkSchemaVersion {
		t.Fatalf("fork_schema_version = %d, want %d", got, ForkSchemaVersion)
	}

	for _, table := range []string{"agent_runs", "artifacts", "missions", "cloud_accounts", "routing_rules"} {
		if !tableExists(db, table) {
			t.Fatalf("fork table %q missing after fresh schema", table)
		}
	}

	// Re-running is a no-op: a second pass must not re-apply any patch.
	if err := EnsureSchema(db); err != nil {
		t.Fatalf("EnsureSchema (second run): %v", err)
	}
	if got := readVersion(t, db, "schema_version"); got != SchemaVersion {
		t.Fatalf("schema_version after rerun = %d, want %d", got, SchemaVersion)
	}
	if got := readVersion(t, db, "fork_schema_version"); got != ForkSchemaVersion {
		t.Fatalf("fork_schema_version after rerun = %d, want %d", got, ForkSchemaVersion)
	}
}

// TestEnsureSchemaConvertsLegacyLedger covers the upgrade path from a database whose
// single schema_version was the pre-split 90.
func TestEnsureSchemaConvertsLegacyLedger(t *testing.T) {
	db := openTestDB(t)
	if err := EnsureSchema(db); err != nil {
		t.Fatalf("EnsureSchema: %v", err)
	}

	// Representative fork-owned row that must survive the ledger rewrite.
	var tenantID string
	if err := db.QueryRow("SELECT id FROM tenants LIMIT 1").Scan(&tenantID); err != nil {
		t.Fatalf("read seeded tenant: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO missions (id, tenant_id, name)
		VALUES ('m1', ?, 'keep me')`, tenantID); err != nil {
		t.Fatalf("seed mission: %v", err)
	}

	// Rewind to the pre-split layout.
	if _, err := db.Exec("DELETE FROM fork_schema_version"); err != nil {
		t.Fatalf("drop fork version: %v", err)
	}
	if _, err := db.Exec("UPDATE schema_version SET version = 90"); err != nil {
		t.Fatalf("rewind schema version: %v", err)
	}

	if err := EnsureSchema(db); err != nil {
		t.Fatalf("EnsureSchema after rewind: %v", err)
	}
	if got := readVersion(t, db, "schema_version"); got != SchemaVersion {
		t.Fatalf("schema_version = %d, want %d", got, SchemaVersion)
	}
	if got := readVersion(t, db, "fork_schema_version"); got != ForkSchemaVersion {
		t.Fatalf("fork_schema_version = %d, want %d", got, ForkSchemaVersion)
	}

	var name string
	if err := db.QueryRow("SELECT name FROM missions WHERE id = 'm1'").Scan(&name); err != nil {
		t.Fatalf("read mission after conversion: %v", err)
	}
	if name != "keep me" {
		t.Fatalf("mission name = %q, want %q", name, "keep me")
	}
}

// TestConvertForkLedgerIgnoresUpstreamOnlyDatabase covers a desktop database that
// was migrated by an upstream build: same version numbers, no fork patches. It must
// not be stamped as already converted.
func TestConvertForkLedgerIgnoresUpstreamOnlyDatabase(t *testing.T) {
	db := openTestDB(t)
	if err := EnsureSchema(db); err != nil {
		t.Fatalf("EnsureSchema: %v", err)
	}
	if _, err := db.Exec("DROP TABLE agent_runs"); err != nil {
		t.Fatalf("drop agent_runs: %v", err)
	}
	if _, err := db.Exec("DELETE FROM fork_schema_version"); err != nil {
		t.Fatalf("drop fork version: %v", err)
	}
	if _, err := db.Exec("UPDATE schema_version SET version = 60"); err != nil {
		t.Fatalf("set schema version: %v", err)
	}

	got, err := convertForkLedger(db, 60)
	if err != nil {
		t.Fatalf("convertForkLedger: %v", err)
	}
	if got != 60 {
		t.Fatalf("upstream version = %d, want 60 (unchanged)", got)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM fork_schema_version").Scan(&count); err != nil {
		t.Fatalf("count fork_schema_version: %v", err)
	}
	if count != 0 {
		t.Fatalf("fork_schema_version has %d rows, want 0 for an upstream-only database", count)
	}
}

// TestConvertForkLedgerIsIdempotent proves a converted database is not converted
// twice, which would corrupt the upstream version.
func TestConvertForkLedgerIsIdempotent(t *testing.T) {
	db := openTestDB(t)
	if err := EnsureSchema(db); err != nil {
		t.Fatalf("EnsureSchema: %v", err)
	}
	// Rewind to the pre-split layout so the first call really converts.
	if _, err := db.Exec("DELETE FROM fork_schema_version"); err != nil {
		t.Fatalf("drop fork version: %v", err)
	}
	if _, err := db.Exec("UPDATE schema_version SET version = 90"); err != nil {
		t.Fatalf("rewind schema version: %v", err)
	}

	converted, err := convertForkLedger(db, 90)
	if err != nil {
		t.Fatalf("convertForkLedger: %v", err)
	}
	if converted != SchemaVersion {
		t.Fatalf("first conversion returned %d, want %d", converted, SchemaVersion)
	}

	second, err := convertForkLedger(db, SchemaVersion)
	if err != nil {
		t.Fatalf("convertForkLedger (second): %v", err)
	}
	if second != SchemaVersion {
		t.Fatalf("second conversion returned %d, want %d", second, SchemaVersion)
	}
	if got := readVersion(t, db, "fork_schema_version"); got != ForkSchemaVersion {
		t.Fatalf("fork_schema_version = %d, want %d", got, ForkSchemaVersion)
	}
}
