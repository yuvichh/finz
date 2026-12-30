package store

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	schema "finz/db"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/pressly/goose/v3"
)

func TestCashflowMigrationReclassifiesExistingRows(t *testing.T) {
	ctx := context.Background()
	base := TestDatabaseURL()
	admin, err := pgx.Connect(ctx, base)
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}
	dbName := "finz_cf_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+dbName); err != nil {
		_ = admin.Close(ctx)
		t.Fatalf("create database: %v", err)
	}
	_ = admin.Close(ctx)
	t.Cleanup(func() {
		cleanup, err := pgx.Connect(context.Background(), base)
		if err != nil {
			return
		}
		defer func() { _ = cleanup.Close(context.Background()) }()
		_, _ = cleanup.Exec(context.Background(), "DROP DATABASE IF EXISTS "+dbName+" WITH (FORCE)")
	})

	url := replaceDBName(base, dbName)
	sqlDB, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sqlDB.Close() }()

	goose.SetBaseFS(schema.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	if err := goose.UpTo(sqlDB, "migrations", 2); err != nil {
		t.Fatalf("migrate to 2: %v", err)
	}

	_, err = sqlDB.Exec(`
INSERT INTO accounts (id, name, type, institution, currency, balance_minor, include_in_safe_to_spend, notes, created_at, updated_at)
VALUES ('acct-1', 'Sample Bank', 'bank', 'Sample', 'INR', 25000000, TRUE, '', NOW(), NOW());
INSERT INTO deposits (id, institution, type, principal_minor, monthly_installment_minor, annual_rate_bps, compounding_per_year, start_date, maturity_date, currency, status, closed_on, closed_value_minor, created_at, updated_at)
VALUES ('dep-1', 'Sample Credit Union', 'fd', 10000000, 0, 700, 4, '2025-01-01', '2026-01-01', 'INR', 'closed', '2026-12-30', 10027000, NOW(), NOW());
INSERT INTO transactions (id, account_id, amount_minor, type, category, note, occurred_on, created_at, updated_at, client_id)
VALUES
  ('txn-salary', 'acct-1', 14500000, 'income', 'Salary', 'December salary', '2026-12-01', NOW(), NOW(), NULL),
  ('txn-close', 'acct-1', 10027000, 'adjustment', 'Deposit close', 'Sample Credit Union fd closed', '2026-12-30', NOW(), NOW(), 'deposit-close-dep-1'),
  ('txn-checkin', 'acct-1', 10000, 'income', 'Miscellaneous / Unaccounted', 'Bank check-in miscellaneous / unaccounted', '2026-12-30', NOW(), NOW(), NULL);
`)
	if err != nil {
		t.Fatal(err)
	}

	if err := goose.UpTo(sqlDB, "migrations", 3); err != nil {
		t.Fatalf("migrate to 3: %v", err)
	}

	var income, expense, transfer, adjustment int64
	if err := sqlDB.QueryRow(`SELECT COALESCE(SUM(amount_minor),0) FROM transactions WHERE type = 'income'`).Scan(&income); err != nil {
		t.Fatal(err)
	}
	if err := sqlDB.QueryRow(`SELECT COALESCE(SUM(-amount_minor),0) FROM transactions WHERE type = 'expense'`).Scan(&expense); err != nil {
		t.Fatal(err)
	}
	if err := sqlDB.QueryRow(`SELECT COALESCE(SUM(amount_minor),0) FROM transactions WHERE type = 'transfer'`).Scan(&transfer); err != nil {
		t.Fatal(err)
	}
	if err := sqlDB.QueryRow(`SELECT COALESCE(SUM(amount_minor),0) FROM transactions WHERE type = 'adjustment'`).Scan(&adjustment); err != nil {
		t.Fatal(err)
	}
	if income != 14500000+27000 {
		t.Fatalf("income = %d", income)
	}
	if expense != 0 {
		t.Fatalf("expense = %d", expense)
	}
	if transfer != 10000000 {
		t.Fatalf("transfer = %d", transfer)
	}
	if adjustment != 10000 {
		t.Fatalf("adjustment = %d", adjustment)
	}

	var closeType, closeCategory string
	var closeAmount int64
	if err := sqlDB.QueryRow(`SELECT type, category, amount_minor FROM transactions WHERE client_id = 'deposit-close-dep-1'`).Scan(&closeType, &closeCategory, &closeAmount); err != nil {
		t.Fatal(err)
	}
	if closeType != "transfer" || closeCategory != "Deposit principal" || closeAmount != 10000000 {
		t.Fatalf("close row = %s %s %d", closeType, closeCategory, closeAmount)
	}
}

func replaceDBName(url, name string) string {
	q := ""
	if i := strings.Index(url, "?"); i >= 0 {
		q = url[i:]
		url = url[:i]
	}
	slash := strings.LastIndex(url, "/")
	if slash < 0 {
		return url + "/" + name + q
	}
	return url[:slash] + "/" + name + q
}
