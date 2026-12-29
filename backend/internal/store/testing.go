package store

import (
	"context"
	"os"
	"strings"
	"testing"

	"finz/internal/db"
	"finz/internal/secrets"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

func TestDatabaseURL() string {
	if v := strings.TrimSpace(os.Getenv("DATABASE_URL")); v != "" {
		return v
	}
	return "postgres://finz:finz@127.0.0.1:5432/finz?sslmode=disable"
}

// OpenForTest opens an isolated PostgreSQL schema, applies migrations, and
// drops the schema when the test finishes.
func OpenForTest(t *testing.T) Store {
	t.Helper()
	ctx := context.Background()
	base := TestDatabaseURL()
	admin, err := pgx.Connect(ctx, base)
	if err != nil {
		t.Fatalf("connect postgres: %v (set DATABASE_URL)", err)
	}
	schemaName := "finz_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schemaName); err != nil {
		_ = admin.Close(ctx)
		t.Fatalf("create schema: %v", err)
	}
	_ = admin.Close(ctx)

	cfg, err := pgxpool.ParseConfig(base)
	if err != nil {
		t.Fatal(err)
	}
	cfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, err := conn.Exec(ctx, "SET search_path TO "+schemaName)
		return err
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	sqlDB := stdlib.OpenDBFromPool(pool)
	if _, err := sqlDB.Exec("SET search_path TO " + schemaName); err != nil {
		_ = sqlDB.Close()
		pool.Close()
		t.Fatal(err)
	}
	if err := Migrate(sqlDB); err != nil {
		_ = sqlDB.Close()
		pool.Close()
		t.Fatalf("migrate: %v", err)
	}
	_ = sqlDB.Close()

	box, err := secrets.New([]byte("finz-test-secret-key"))
	if err != nil {
		pool.Close()
		t.Fatal(err)
	}
	st := &Postgres{pool: pool, q: db.New(pool), box: box}

	t.Cleanup(func() {
		pool.Close()
		cleanup, err := pgx.Connect(context.Background(), base)
		if err != nil {
			return
		}
		defer func() { _ = cleanup.Close(context.Background()) }()
		_, _ = cleanup.Exec(context.Background(), "DROP SCHEMA IF EXISTS "+schemaName+" CASCADE")
	})
	return st
}
