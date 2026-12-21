package database

import (
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

var ConvertSchemeForMigrateForTest = convertSchemeForMigrate

// Close the migrate instance before invoking Migrate again to avoid locking the database.
func NewMigrateInstanceForTest(dsn string) (*migrate.Migrate, error) {
	src, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		return nil, err
	}
	return migrate.NewWithSourceInstance("iofs", src, convertSchemeForMigrate(dsn))
}
