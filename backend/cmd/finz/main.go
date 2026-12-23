package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"finz/internal/api"
	"finz/internal/auth"
	"finz/internal/config"
	"finz/internal/domain"
	"finz/internal/mcp"
	"finz/internal/seed"
	"finz/internal/store"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		if err := runMigrate(os.Args[2:]); err != nil {
			log.Fatal(err)
		}
		return
	}

	seedFlag := flag.Bool("seed", false, "reset and load demo data on start")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	st, err := store.OpenPostgres(context.Background(), cfg.DatabaseURL, cfg.DataDir)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	if *seedFlag {
		if err := seed.Apply(context.Background(), st, domain.New(st)); err != nil {
			log.Fatal(err)
		}
		log.Printf("seeded demo data")
	}

	apiServer := api.New(st, cfg.AllowDevSeed)
	mcpServer := mcp.NewWithMarket(st, apiServer.Market)
	apiServer.Router.Handle("/mcp", mcpServer)
	apiServer.Router.Handle("/mcp/", mcpServer)

	handler := auth.Middleware(cfg.APIToken, auth.SkipPublic)(apiServer.Router)

	if cfg.TokenGenerated {
		fmt.Fprintf(os.Stderr, "Generated local API token (also saved to %s/api_token):\n%s\n", cfg.DataDir, cfg.APIToken)
	} else {
		fmt.Fprintf(os.Stderr, "Using API token from env or %s/api_token\n", cfg.DataDir)
	}
	log.Printf("Finz listening on %s  docs=/docs  mcp=/mcp", cfg.Addr)
	if err := http.ListenAndServe(cfg.Addr, handler); err != nil {
		log.Fatal(err)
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
	defer db.Close()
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
