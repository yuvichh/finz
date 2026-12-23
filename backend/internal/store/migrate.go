package store

import (
	"database/sql"
	"fmt"

	"finz/db"

	"github.com/pressly/goose/v3"
)

func Migrate(sqlDB *sql.DB) error {
	goose.SetBaseFS(schema.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	if err := goose.Up(sqlDB, "migrations"); err != nil {
		return fmt.Errorf("goose up: %w", err)
	}
	return nil
}

func MigrateDown(sqlDB *sql.DB) error {
	goose.SetBaseFS(schema.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	if err := goose.DownTo(sqlDB, "migrations", 0); err != nil {
		return fmt.Errorf("goose down: %w", err)
	}
	return nil
}
