package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"os"

	"finz/internal/api"
	"finz/internal/auth"
	"finz/internal/backup"
	"finz/internal/config"
	"finz/internal/domain"
	"finz/internal/httpserver"
	"finz/internal/mcp"
	"finz/internal/seed"
	"finz/internal/store"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	logger := httpserver.NewLogger()
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "migrate":
			if err := runMigrate(os.Args[2:]); err != nil {
				logger.Error("migrate", "err", err.Error())
				os.Exit(1)
			}
			return
		case "backup":
			if err := runBackup(os.Args[2:]); err != nil {
				logger.Error("backup", "err", err.Error())
				os.Exit(1)
			}
			return
		case "restore":
			if err := runRestore(os.Args[2:]); err != nil {
				logger.Error("restore", "err", err.Error())
				os.Exit(1)
			}
			return
		}
	}

	seedFlag := flag.Bool("seed", false, "reset and load demo data on start")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config", "err", err.Error())
		os.Exit(1)
	}
	st, err := store.OpenPostgres(context.Background(), cfg.DatabaseURL, cfg.DataDir, cfg.Production)
	if err != nil {
		logger.Error("database", "err", err.Error())
		os.Exit(1)
	}
	defer func() { _ = st.Close() }()

	if *seedFlag {
		if !cfg.AllowDevSeed {
			logger.Error("seed", "err", "dev seed is disabled")
			os.Exit(1)
		}
		if err := seed.Apply(context.Background(), st, domain.New(st)); err != nil {
			logger.Error("seed", "err", err.Error())
			os.Exit(1)
		}
		logger.Info("seeded demo data")
	}

	apiServer := api.New(st, cfg.AllowDevSeed)
	mcpServer := mcp.NewWithMarket(st, apiServer.Market)
	apiServer.Router.Handle("/mcp", mcpServer)
	apiServer.Router.Handle("/mcp/", mcpServer)

	handler := auth.Middleware(cfg.APIToken, auth.SkipPublic, auth.NewLimiter(8, 0))(apiServer.Router)

	if cfg.TokenGenerated {
		fmt.Fprintf(os.Stderr, "Generated local API token (also saved to %s/api_token)\n", cfg.DataDir)
	} else if !cfg.Production {
		fmt.Fprintf(os.Stderr, "Using API token from env or %s/api_token\n", cfg.DataDir)
	}
	logger.Info("starting", "env", cfg.Env, "addr", cfg.Addr, "dev_seed", cfg.AllowDevSeed)
	if err := httpserver.Serve(cfg.Addr, handler, logger); err != nil {
		logger.Error("server", "err", err.Error())
		os.Exit(1)
	}
}

func runMigrate(args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	dir := "up"
	if len(args) > 0 {
		dir = args[0]
	}
	switch dir {
	case "up":
		return store.Migrate(db)
	case "down":
		return store.MigrateDown(db)
	default:
		return fmt.Errorf("usage: finz migrate [up|down]")
	}
}

func runBackup(args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	out := "finz.dump"
	if len(args) > 0 {
		out = args[0]
	}
	return backup.Dump(cfg.DatabaseURL, out)
}

func runRestore(args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if len(args) == 0 {
		return fmt.Errorf("usage: finz restore <dump-file>")
	}
	return backup.Restore(cfg.DatabaseURL, args[0])
}
