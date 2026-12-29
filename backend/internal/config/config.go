package config

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	EnvDevelopment = "development"
	EnvProduction  = "production"

	// DefaultDevToken is accepted only outside production.
	DefaultDevToken = "dev-local-token"
)

type Config struct {
	Env            string
	Production     bool
	Addr           string
	DatabaseURL    string
	APIToken       string
	TokenGenerated bool
	DataDir        string
	SeedOnStart    bool
	AllowDevSeed   bool
	MaxBodyBytes   int64
}

func Load() (Config, error) {
	env := strings.ToLower(strings.TrimSpace(envOr("FINZ_ENV", EnvDevelopment)))
	if env != EnvDevelopment && env != EnvProduction {
		return Config{}, fmt.Errorf("FINZ_ENV must be development or production")
	}
	production := env == EnvProduction

	cfg := Config{
		Env:          env,
		Production:   production,
		Addr:         listenAddr(),
		DatabaseURL:  strings.TrimSpace(os.Getenv("DATABASE_URL")),
		APIToken:     strings.TrimSpace(os.Getenv("FINZ_API_TOKEN")),
		DataDir:      envOr("FINZ_DATA_DIR", "data"),
		AllowDevSeed: allowDevSeed(production),
		MaxBodyBytes: 2 << 20,
	}

	if production {
		if cfg.DatabaseURL == "" {
			return cfg, fmt.Errorf("DATABASE_URL is required in production")
		}
		if cfg.APIToken == "" {
			return cfg, fmt.Errorf("FINZ_API_TOKEN is required in production")
		}
		if isDefaultToken(cfg.APIToken) {
			return cfg, fmt.Errorf("FINZ_API_TOKEN must not be a default development token in production")
		}
		if strings.TrimSpace(os.Getenv("FINZ_SECRET_KEY")) == "" {
			return cfg, fmt.Errorf("FINZ_SECRET_KEY is required in production")
		}
	} else {
		if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
			return cfg, err
		}
		if cfg.DatabaseURL == "" {
			cfg.DatabaseURL = "postgres://finz:finz@127.0.0.1:5432/finz?sslmode=disable"
		}
		if cfg.APIToken == "" {
			tokenPath := filepath.Join(cfg.DataDir, "api_token")
			if b, err := os.ReadFile(tokenPath); err == nil && len(strings.TrimSpace(string(b))) > 0 {
				cfg.APIToken = strings.TrimSpace(string(b))
			} else {
				tok, err := randomToken()
				if err != nil {
					return cfg, err
				}
				if err := os.WriteFile(tokenPath, []byte(tok+"\n"), 0o600); err != nil {
					return cfg, err
				}
				cfg.APIToken = tok
				cfg.TokenGenerated = true
			}
		}
	}

	if !strings.HasPrefix(cfg.DatabaseURL, "postgres://") && !strings.HasPrefix(cfg.DatabaseURL, "postgresql://") {
		return cfg, fmt.Errorf("DATABASE_URL must be a postgres:// or postgresql:// URL")
	}
	return cfg, nil
}

func listenAddr() string {
	if v := strings.TrimSpace(os.Getenv("FINZ_ADDR")); v != "" {
		return v
	}
	if v := strings.TrimSpace(os.Getenv("PORT")); v != "" {
		if strings.Contains(v, ":") {
			return v
		}
		return ":" + v
	}
	return ":8080"
}

func allowDevSeed(production bool) bool {
	v := strings.TrimSpace(os.Getenv("FINZ_DEV"))
	if production {
		return v == "1"
	}
	return v != "0"
}

func isDefaultToken(token string) bool {
	switch strings.TrimSpace(token) {
	case DefaultDevToken, "changeme", "token", "secret":
		return true
	default:
		return false
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func randomToken() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "finz_" + hex.EncodeToString(b), nil
}

func ParsePort(addr string) int {
	addr = strings.TrimPrefix(addr, ":")
	n, _ := strconv.Atoi(addr)
	return n
}
