package migrate

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"subscription-aggregator-test/internal/config"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

// Run выполняет миграции из папки migrations (файлы *.up.sql).
func Run(cfg config.DatabaseCfg, migrationsDir string) error {
	if migrationsDir == "" {
		migrationsDir = "migrations"
	}
	absPath, err := filepath.Abs(migrationsDir)
	if err != nil {
		return fmt.Errorf("resolve migrations path: %w", err)
	}
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return fmt.Errorf("migrations directory not found: %s", absPath)
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DB)

	m, err := migrate.New("file://"+absPath, dsn)
	if err != nil {
		return fmt.Errorf("create migrator: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("run migrations: %w", err)
	}
	if err == migrate.ErrNoChange {
		slog.Info("migrations: no new migrations to apply")
		return nil
	}
	slog.Info("migrations applied successfully", "dir", absPath)
	return nil
}

// RunContext вызывает Run в горутине с отменой по context (для таймаута).
func RunContext(ctx context.Context, cfg config.DatabaseCfg, migrationsDir string) error {
	done := make(chan error, 1)
	go func() { done <- Run(cfg, migrationsDir) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
