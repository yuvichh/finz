package backup

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"finz/internal/models"
	"finz/internal/store"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func TestDumpAndRestoreRoundTrip(t *testing.T) {
	ctx := context.Background()
	base := store.TestDatabaseURL()
	admin, err := pgx.Connect(ctx, base)
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}
	dbName := "finz_bak_" + strings.ReplaceAll(uuid.NewString(), "-", "")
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
	secretDir := t.TempDir()
	st, err := store.OpenPostgres(ctx, url, secretDir, false)
	if err != nil {
		t.Fatal(err)
	}
	acct, err := st.CreateAccount(ctx, models.Account{
		Name: "Sample Bank", Type: models.AccountBank, Institution: "Sample", Currency: "INR",
		BalanceMinor: 1234500, IncludeInSafeToSpend: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.PutSecret(ctx, "zerodha.api_key", []byte("fake-broker-key")); err != nil {
		t.Fatal(err)
	}
	_ = st.Close()

	dumpPath := filepath.Join(t.TempDir(), "finz.dump")
	if err := Dump(url, dumpPath); err != nil {
		t.Fatal(err)
	}

	st, err = store.OpenPostgres(ctx, url, secretDir, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Reset(ctx); err != nil {
		t.Fatal(err)
	}
	if err := st.DeleteSecret(ctx, "zerodha.api_key"); err != nil {
		t.Fatal(err)
	}
	_ = st.Close()

	if err := Restore(url, dumpPath); err != nil {
		t.Fatal(err)
	}

	live, err := store.OpenPostgres(ctx, url, secretDir, false)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = live.Close() }()
	got, err := live.GetAccount(ctx, acct.ID)
	if err != nil {
		t.Fatalf("restored account: %v", err)
	}
	if got.BalanceMinor != 1234500 || got.Name != "Sample Bank" {
		t.Fatalf("unexpected restored account: %+v", got)
	}
	secret, err := live.GetSecret(ctx, "zerodha.api_key")
	if err != nil {
		t.Fatalf("restored secret: %v", err)
	}
	if string(secret) != "fake-broker-key" {
		t.Fatalf("secret mismatch")
	}
}

func TestDropUnknownRestoreSets(t *testing.T) {
	in := strings.Join([]string{
		"SET statement_timeout = 0;",
		"SET transaction_timeout = 0;",
		"SET client_encoding = 'UTF8';",
		"SET ROLE finz;",
		"CREATE TABLE sample (id integer);",
	}, "\n")
	known := map[string]struct{}{
		"statement_timeout": {},
		"client_encoding":   {},
	}
	got := dropUnknownSets(in, known)
	if strings.Contains(got, "transaction_timeout") {
		t.Fatalf("unknown server setting was kept:\n%s", got)
	}
	for _, want := range []string{"statement_timeout", "client_encoding", "SET ROLE finz", "CREATE TABLE sample"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
}

func replaceDBName(url, name string) string {
	// postgres://user:pass@host:port/dbname?sslmode=disable
	q := ""
	if i := strings.Index(url, "?"); i >= 0 {
		q = url[i:]
		url = url[:i]
	}
	slash := strings.LastIndex(url, "/")
	if slash < 0 {
		return url + "/" + name + q
	}
	return fmt.Sprintf("%s/%s%s", url[:slash], name, q)
}
