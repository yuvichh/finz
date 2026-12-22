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

type Config struct {
	Addr           string
	DatabaseURL    string
	APIToken       string
	TokenGenerated bool
	DataDir        string
	SeedOnStart    bool
	AllowDevSeed   bool
}

func Load() (Config, error) {
	cfg := Config{
		Addr:         envOr("FINZ_ADDR", ":8080"),
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		APIToken:     os.Getenv("FINZ_API_TOKEN"),
		DataDir:      envOr("FINZ_DATA_DIR", "data"),
		AllowDevSeed: envOr("FINZ_DEV", "1") != "0",
	}
	if cfg.DatabaseURL == "" {
		if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
			return cfg, err
		}
		cfg.DatabaseURL = "sqlite://" + filepath.Join(cfg.DataDir, "finz.db")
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
			if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
				return cfg, err
			}
			if err := os.WriteFile(tokenPath, []byte(tok+"\n"), 0o600); err != nil {
				return cfg, err
			}
			cfg.APIToken = tok
			cfg.TokenGenerated = true
		}
	}
	return cfg, nil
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

func (c Config) SQLitePath() (string, error) {
	u := c.DatabaseURL
	switch {
	case strings.HasPrefix(u, "sqlite://"):
		return strings.TrimPrefix(u, "sqlite://"), nil
	case strings.HasPrefix(u, "file:"):
		return strings.TrimPrefix(u, "file:"), nil
	case strings.HasSuffix(u, ".db"):
		return u, nil
	case strings.HasPrefix(u, "postgres://") || strings.HasPrefix(u, "postgresql://"):
		return "", fmt.Errorf("postgres DATABASE_URL is reserved for a later swap; Phase 1 uses SQLite")
	default:
		return u, nil
	}
}
