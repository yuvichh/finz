package main

import (
	"context"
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
)

func main() {
	seedFlag := flag.Bool("seed", false, "reset and load demo data on start")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	path, err := cfg.SQLitePath()
	if err != nil {
		log.Fatal(err)
	}
	st, err := store.OpenSQLite(path)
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
	log.Printf("Finz listening on %s  docs=/docs  mcp=/mcp  db=%s", cfg.Addr, path)
	if err := http.ListenAndServe(cfg.Addr, handler); err != nil {
		log.Fatal(err)
	}
}
