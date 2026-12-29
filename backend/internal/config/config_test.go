package config

import (
	"os"
	"strings"
	"testing"
)

func TestProductionRequiresSecrets(t *testing.T) {
	t.Setenv("FINZ_ENV", "production")
	t.Setenv("DATABASE_URL", "postgres://finz:finz@127.0.0.1:5432/finz?sslmode=disable")
	t.Setenv("FINZ_API_TOKEN", "")
	t.Setenv("FINZ_SECRET_KEY", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")
	t.Setenv("FINZ_DATA_DIR", t.TempDir())
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "FINZ_API_TOKEN") {
		t.Fatalf("expected missing token error, got %v", err)
	}

	t.Setenv("FINZ_API_TOKEN", DefaultDevToken)
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "default") {
		t.Fatalf("expected default token rejection, got %v", err)
	}

	t.Setenv("FINZ_API_TOKEN", "prod-owner-token-not-default")
	t.Setenv("FINZ_SECRET_KEY", "")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "FINZ_SECRET_KEY") {
		t.Fatalf("expected missing secret error, got %v", err)
	}

	t.Setenv("FINZ_SECRET_KEY", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")
	t.Setenv("DATABASE_URL", "")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("expected missing database error, got %v", err)
	}
}

func TestProductionDisablesDevSeedByDefault(t *testing.T) {
	t.Setenv("FINZ_ENV", "production")
	t.Setenv("DATABASE_URL", "postgres://finz:finz@127.0.0.1:5432/finz?sslmode=disable")
	t.Setenv("FINZ_API_TOKEN", "prod-owner-token-not-default")
	t.Setenv("FINZ_SECRET_KEY", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")
	_ = os.Unsetenv("FINZ_DEV")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AllowDevSeed {
		t.Fatal("dev seed should be off by default in production")
	}
	if cfg.TokenGenerated {
		t.Fatal("production must not generate a token")
	}
}

func TestHonoursPORT(t *testing.T) {
	t.Setenv("FINZ_ENV", "development")
	t.Setenv("FINZ_ADDR", "")
	t.Setenv("PORT", "9090")
	t.Setenv("FINZ_DATA_DIR", t.TempDir())
	t.Setenv("FINZ_API_TOKEN", "dev-local-token")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":9090" {
		t.Fatalf("addr %s", cfg.Addr)
	}
}

func TestProductionHonoursPORT(t *testing.T) {
	t.Setenv("FINZ_ENV", "production")
	t.Setenv("DATABASE_URL", "postgres://finz:finz@127.0.0.1:5432/finz?sslmode=disable")
	t.Setenv("FINZ_API_TOKEN", "prod-owner-token-not-default")
	t.Setenv("FINZ_SECRET_KEY", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")
	t.Setenv("FINZ_ADDR", "")
	t.Setenv("PORT", "10000")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":10000" {
		t.Fatalf("addr %s", cfg.Addr)
	}
}

func TestDevelopmentDoesNotRequireSecretKey(t *testing.T) {
	t.Setenv("FINZ_ENV", "development")
	t.Setenv("FINZ_DATA_DIR", t.TempDir())
	t.Setenv("FINZ_API_TOKEN", "dev-local-token")
	_ = os.Unsetenv("FINZ_SECRET_KEY")
	if _, err := Load(); err != nil {
		t.Fatal(err)
	}
}
