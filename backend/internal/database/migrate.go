package database

import (
	"embed"
	"errors"
	"log/slog"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/rotisserie/eris"
)

//go:embed all:migrations
var migrationsFS embed.FS

func Migrate(url string) error {
	src, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		return eris.Wrap(err, "database: open migrations FS")
	}
	defer func() {
		if err := src.Close(); err != nil {
			slog.Warn("database: close migrations source", "err", err)
		}
	}()

	migURL := convertSchemeForMigrate(url)
	m, err := migrate.NewWithSourceInstance("iofs", src, migURL)
	if err != nil {
		return eris.Wrap(err, "database: init migrate")
	}
	defer func() {
		if srcErr, dbErr := m.Close(); srcErr != nil || dbErr != nil {
			slog.Warn("database: close migrate runner", "src_err", srcErr, "db_err", dbErr)
		}
	}()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return eris.Wrap(err, "database: migrate up")
	}
	return nil
}

// The golang-migrate pgx/v5 driver expects the pgx5 scheme.
func convertSchemeForMigrate(url string) string {
	if strings.HasPrefix(url, "postgresql://") {
		return "pgx5://" + strings.TrimPrefix(url, "postgresql://")
	}
	if strings.HasPrefix(url, "postgres://") {
		return "pgx5://" + strings.TrimPrefix(url, "postgres://")
	}
	return url
}
