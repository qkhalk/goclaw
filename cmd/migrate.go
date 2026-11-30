package cmd

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/spf13/cobra"

	"github.com/nextlevelbuilder/goclaw/internal/backup"
	"github.com/nextlevelbuilder/goclaw/internal/config"
	"github.com/nextlevelbuilder/goclaw/internal/upgrade"
	"github.com/nextlevelbuilder/goclaw/internal/upgrade/forkmigrations"
)

var migrationsDir string

func resolveMigrationsDir() string {
	if migrationsDir != "" {
		return migrationsDir
	}
	// Allow env override (used by Docker entrypoint).
	if v := os.Getenv("GOCLAW_MIGRATIONS_DIR"); v != "" {
		return v
	}
	// Default: ./migrations relative to the executable's working directory.
	exe, err := os.Executable()
	if err != nil {
		return "migrations"
	}
	return filepath.Join(filepath.Dir(exe), "migrations")
}

// newMigrator opens the upstream migration chain (migrations/*.sql) against the
// default schema_migrations ledger.
func newMigrator(dsn string) (*migrate.Migrate, error) {
	return forkmigrations.OpenUpstream(dsn, resolveMigrationsDir())
}

// newForkMigrator opens the fork migration chain (migrations/fork/*.sql) against
// the fork_schema_migrations ledger.
func newForkMigrator(dsn string) (*migrate.Migrate, error) {
	return forkmigrations.OpenFork(dsn, resolveMigrationsDir())
}

// prepareLedger rewrites a pre-split migration ledger before anything else runs.
// It is a no-op on a fresh or already converted database.
func prepareLedger(ctx context.Context, dsn string) error {
	opts := forkmigrations.ConvertOptions{
		BackupPath:   preConversionBackupPath(),
		DumpDatabase: func(ctx context.Context, w io.Writer) error { return backup.DumpDatabase(ctx, dsn, w) },
		SkipBackup:   os.Getenv("GOCLAW_SKIP_MIGRATION_BACKUP") == "1",
		Log:          slog.Default(),
	}
	if opts.SkipBackup {
		slog.Warn("security.migration_backup_skipped: GOCLAW_SKIP_MIGRATION_BACKUP=1, converting without a dump")
	}
	converted, err := forkmigrations.Convert(ctx, dsn, resolveMigrationsDir(), opts)
	if err != nil {
		return err
	}
	if converted {
		slog.Info("migration ledger converted to the split layout")
	}
	return nil
}

// preConversionBackupPath is where a ledger conversion writes its dump.
func preConversionBackupPath() string {
	dir := os.TempDir()
	if cfg, err := config.Load(resolveConfigPath()); err == nil {
		if dataDir := cfg.ResolvedDataDir(); dataDir != "" {
			dir = dataDir
		}
	}
	return filepath.Join(dir, "backups",
		"pre-fork-ledger-"+time.Now().UTC().Format("20060102-150405")+".sql")
}

func resolveDSN() (string, error) {
	// DSN comes from environment only (secret, never in config.json).
	// config.Load also reads GOCLAW_POSTGRES_DSN into cfg.Database.PostgresDSN.
	cfg, err := config.Load(resolveConfigPath())
	if err != nil {
		return "", fmt.Errorf("load config: %w", err)
	}
	dsn := cfg.Database.PostgresDSN
	if dsn == "" {
		return "", fmt.Errorf("GOCLAW_POSTGRES_DSN environment variable is not set")
	}
	return dsn, nil
}

func migrateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "Database migration management",
	}

	cmd.PersistentFlags().StringVar(&migrationsDir, "migrations-dir", "", "path to migrations directory (default: ./migrations)")

	cmd.AddCommand(migrateUpCmd())
	cmd.AddCommand(migrateDownCmd())
	cmd.AddCommand(migrateVersionCmd())
	cmd.AddCommand(migrateForceCmd())
	cmd.AddCommand(migrateGotoCmd())
	cmd.AddCommand(migrateDropCmd())

	return cmd
}

func migrateUpCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "up",
		Short: "Apply all pending migrations (upstream chain, then fork chain)",
		RunE: func(cmd *cobra.Command, args []string) error {
			dsn, err := resolveDSN()
			if err != nil {
				return err
			}
			ctx := cmd.Context()
			if err := prepareLedger(ctx, dsn); err != nil {
				return err
			}

			m, err := newMigrator(dsn)
			if err != nil {
				return err
			}
			if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
				return fmt.Errorf("migrate up: %w", err)
			}
			v, dirty, _ := m.Version()
			_, _ = m.Close()
			slog.Info("upstream migration complete", "version", v, "dirty", dirty)

			fm, err := newForkMigrator(dsn)
			if err != nil {
				return err
			}
			if err := fm.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
				return fmt.Errorf("fork migrate up: %w", err)
			}
			fv, fdirty, _ := fm.Version()
			_, _ = fm.Close()
			slog.Info("fork migration complete", "version", fv, "dirty", fdirty)

			// Run pending data hooks after SQL migrations.
			db, dbErr := sql.Open("pgx", dsn)
			if dbErr != nil {
				slog.Warn("could not connect for data hooks", "error", dbErr)
				return nil
			}
			defer db.Close()

			count, hookErr := upgrade.RunPendingHooks(context.Background(), db)
			if hookErr != nil {
				slog.Warn("data hooks failed", "error", hookErr)
			} else if count > 0 {
				slog.Info("data hooks applied", "count", count)
			}

			return nil
		},
	}
}

// openLedger opens the ledger selected by the command's --fork flag.
func openLedger(dsn string, fork bool) (*migrate.Migrate, error) {
	if fork {
		return newForkMigrator(dsn)
	}
	return newMigrator(dsn)
}

func migrateDownCmd() *cobra.Command {
	var (
		steps    int
		forkOnly bool
	)
	cmd := &cobra.Command{
		Use:   "down",
		Short: "Roll back migrations (default: 1 step on the upstream ledger)",
		Long: "Roll back migrations. By default this walks the upstream ledger; pass\n" +
			"--fork to walk the fork ledger instead.",
		RunE: func(cmd *cobra.Command, args []string) error {
			dsn, err := resolveDSN()
			if err != nil {
				return err
			}
			m, err := openLedger(dsn, forkOnly)
			if err != nil {
				return err
			}
			defer m.Close()

			if steps <= 0 {
				steps = 1
			}
			if err := m.Steps(-steps); err != nil && !errors.Is(err, migrate.ErrNoChange) {
				return fmt.Errorf("migrate down: %w", err)
			}

			v, dirty, _ := m.Version()
			slog.Info("rollback complete", "version", v, "dirty", dirty, "fork", forkOnly)
			return nil
		},
	}
	cmd.Flags().IntVarP(&steps, "steps", "n", 1, "number of steps to roll back")
	cmd.Flags().BoolVar(&forkOnly, "fork", false, "operate on the fork ledger (fork_schema_migrations)")
	return cmd
}

func migrateVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Show current migration versions for both ledgers",
		RunE: func(cmd *cobra.Command, args []string) error {
			dsn, err := resolveDSN()
			if err != nil {
				return err
			}
			m, err := newMigrator(dsn)
			if err != nil {
				return err
			}
			v, dirty, err := m.Version()
			_, _ = m.Close()
			if err != nil {
				return fmt.Errorf("get upstream version: %w", err)
			}
			fmt.Printf("upstream: version %d, dirty %v\n", v, dirty)

			fm, err := newForkMigrator(dsn)
			if err != nil {
				return err
			}
			fv, fdirty, err := fm.Version()
			_, _ = fm.Close()
			if err != nil {
				return fmt.Errorf("get fork version: %w", err)
			}
			fmt.Printf("fork:     version %d, dirty %v\n", fv, fdirty)
			return nil
		},
	}
}

func migrateForceCmd() *cobra.Command {
	var forkOnly bool
	cmd := &cobra.Command{
		Use:   "force <version>",
		Short: "Force set migration version (no migration applied)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			version, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid version: %w", err)
			}
			dsn, err := resolveDSN()
			if err != nil {
				return err
			}
			m, err := openLedger(dsn, forkOnly)
			if err != nil {
				return err
			}
			defer m.Close()

			if err := m.Force(version); err != nil {
				return fmt.Errorf("force version: %w", err)
			}
			slog.Info("forced version", "version", version, "fork", forkOnly)
			return nil
		},
	}
	cmd.Flags().BoolVar(&forkOnly, "fork", false, "operate on the fork ledger (fork_schema_migrations)")
	return cmd
}

func migrateGotoCmd() *cobra.Command {
	var forkOnly bool
	cmd := &cobra.Command{
		Use:   "goto <version>",
		Short: "Migrate to a specific version",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			version, err := strconv.ParseUint(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid version: %w", err)
			}
			dsn, err := resolveDSN()
			if err != nil {
				return err
			}
			m, err := openLedger(dsn, forkOnly)
			if err != nil {
				return err
			}
			defer m.Close()

			if err := m.Migrate(uint(version)); err != nil && !errors.Is(err, migrate.ErrNoChange) {
				return fmt.Errorf("migrate goto: %w", err)
			}
			slog.Info("migrated to version", "version", version, "fork", forkOnly)
			return nil
		},
	}
	cmd.Flags().BoolVar(&forkOnly, "fork", false, "operate on the fork ledger (fork_schema_migrations)")
	return cmd
}

func migrateDropCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "drop",
		Short: "Drop all tables (DANGEROUS)",
		RunE: func(cmd *cobra.Command, args []string) error {
			dsn, err := resolveDSN()
			if err != nil {
				return err
			}
			m, err := newMigrator(dsn)
			if err != nil {
				return err
			}
			defer m.Close()

			if err := m.Drop(); err != nil {
				return fmt.Errorf("drop: %w", err)
			}
			slog.Info("all tables dropped")
			return nil
		},
	}
}
