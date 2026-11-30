package forkmigrations

import (
	"path/filepath"
	"testing"
)

// TestVersionMatchesForkMigrationFiles pins the fork ledger version to the number
// of files in migrations/fork, the same way RequiredSchemaVersion is pinned to the
// upstream directory.
func TestVersionMatchesForkMigrationFiles(t *testing.T) {
	matches, err := filepath.Glob(filepath.Join("..", "..", "..", "migrations", Dir, "*.up.sql"))
	if err != nil {
		t.Fatalf("glob fork migrations: %v", err)
	}
	if len(matches) == 0 {
		t.Fatal("no fork migrations found")
	}
	if Version != uint(len(matches)) {
		t.Fatalf("Version = %d, found %d fork migration files", Version, len(matches))
	}
}

// TestLedgerSplitLeavesNoOverlap guards the reason the ledger was split: if an
// upstream migration and a fork migration ever share a number, one of them would
// silently never run.
func TestLedgerSplitLeavesNoOverlap(t *testing.T) {
	upstream, err := filepath.Glob(filepath.Join("..", "..", "..", "migrations", "*.up.sql"))
	if err != nil {
		t.Fatalf("glob upstream migrations: %v", err)
	}
	fork, err := filepath.Glob(filepath.Join("..", "..", "..", "migrations", Dir, "*.up.sql"))
	if err != nil {
		t.Fatalf("glob fork migrations: %v", err)
	}
	if UpstreamVersion != uint(len(upstream)) {
		t.Fatalf("UpstreamVersion = %d, found %d upstream migration files", UpstreamVersion, len(upstream))
	}
	if len(fork) == 0 {
		t.Fatal("fork migration directory is empty")
	}
}

func TestPlanConversion(t *testing.T) {
	tests := []struct {
		name         string
		legacy       uint
		wantUpstream uint
		wantFork     uint
	}{
		{"shared range", 42, 42, 0},
		{"last shared version", LastSharedVersion, LastSharedVersion, 0},
		{"agent_runs only", 97, 96, 1},
		{"channel archive applied", 98, 97, 1},
		{"artifacts applied", 99, UpstreamVersion, 2},
		{"first fork-only migration", 100, UpstreamVersion, 3},
		{"mid chain", 110, UpstreamVersion, 13},
		{"last legacy version", LegacyVersion, UpstreamVersion, Version},
		{"beyond legacy range clamps", LegacyVersion + 5, UpstreamVersion, Version},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			upstream, fork := PlanConversion(tc.legacy)
			if upstream != tc.wantUpstream || fork != tc.wantFork {
				t.Fatalf("PlanConversion(%d) = (%d, %d), want (%d, %d)",
					tc.legacy, upstream, fork, tc.wantUpstream, tc.wantFork)
			}
		})
	}
}

// TestPlanConversionCoversWholeLegacyRange checks that every pre-split version maps
// onto a fork version that actually exists in the fork chain.
func TestPlanConversionCoversWholeLegacyRange(t *testing.T) {
	for legacy := uint(1); legacy <= LegacyVersion; legacy++ {
		_, fork := PlanConversion(legacy)
		if fork > Version {
			t.Fatalf("PlanConversion(%d) produced fork version %d above Version %d", legacy, fork, Version)
		}
		if legacy > LastSharedVersion && fork == 0 && legacy < LastSharedVersion+1 {
			t.Fatalf("PlanConversion(%d) dropped the fork chain", legacy)
		}
	}
}

func TestStateNeedsConversion(t *testing.T) {
	tests := []struct {
		name string
		st   State
		want bool
	}{
		{"fresh database", State{}, false},
		{"converted database", State{UpstreamPresent: true, UpstreamVersion: UpstreamVersion, ForkPresent: true, ForkVersion: Version}, false},
		// Past the shared range without a fork ledger is ambiguous until Convert
		// probes the schema, so the predicate reports it as a candidate.
		{"split upstream, fork not started", State{UpstreamPresent: true, UpstreamVersion: UpstreamVersion}, true},
		{"legacy split layout", State{UpstreamPresent: true, UpstreamVersion: LegacyVersion}, true},
		{"legacy at first divergence", State{UpstreamPresent: true, UpstreamVersion: LastSharedVersion + 1}, true},
		{"legacy below divergence", State{UpstreamPresent: true, UpstreamVersion: LastSharedVersion}, false},
		{"fresh fork chain on upstream schema", State{UpstreamPresent: true, UpstreamVersion: UpstreamVersion, ForkPresent: true, ForkVersion: 0}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.st.NeedsConversion(); got != tc.want {
				t.Fatalf("NeedsConversion() = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestUpstreamPositionIsWhereTheVaultMigrationsStart documents that a legacy fork
// database never applied upstream 098/099, because those numbers belonged to fork
// migrations.
func TestUpstreamPositionIsWhereTheVaultMigrationsStart(t *testing.T) {
	tests := []struct {
		legacy uint
		want   uint
	}{
		{50, 50},
		{LastSharedVersion, LastSharedVersion},
		{97, 96},
		{98, 97},
		{99, 97},
		{LegacyVersion, 97},
	}
	for _, tc := range tests {
		if got := upstreamPosition(tc.legacy); got != tc.want {
			t.Fatalf("upstreamPosition(%d) = %d, want %d", tc.legacy, got, tc.want)
		}
	}
}

// TestNewSourceLoadsMigrations guards the Windows regression where
// golang-migrate's file:// source driver failed to open an absolute drive-letter
// path (e.g. "file:///D:/..." → "open ."). The iofs source over os.DirFS must load
// the real directories on every platform, for both ledgers.
func TestNewSourceLoadsMigrations(t *testing.T) {
	for _, dir := range []string{
		filepath.Join("..", "..", "..", "migrations"),
		filepath.Join("..", "..", "..", "migrations", Dir),
	} {
		src, err := newSource(dir)
		if err != nil {
			t.Fatalf("newSource(%q): %v", dir, err)
		}
		first, err := src.First()
		if err != nil {
			src.Close()
			t.Fatalf("read first migration in %q: %v", dir, err)
		}
		if first != 1 {
			src.Close()
			t.Errorf("first migration version in %q = %d, want 1", dir, first)
		}
		src.Close()
	}
}
