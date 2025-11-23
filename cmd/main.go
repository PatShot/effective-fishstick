package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/patshot/go_api_prac/internal/env"
)

func main() {
	// Top Level Context
	ctx := context.Background()
	
	// Structured Logging
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := config{
		addr: ":8080",
		db: dbConfig{
			dsn: env.GetString("GOOSE_DBSTRING", "postgres://postgres:postgres@localhost:5433/postgres?sslmode=disable"),
		},
	}

	// Connect to postgres on docker
	conn, err := pgx.Connect(ctx, cfg.db.dsn)
	if err != nil {
		panic(err)
	}
	defer conn.Close(ctx)
	
	slog.Info("Connected to postgres", "dsn", cfg.db.dsn)

	api := application {
		config: cfg,
		db: conn,
	}


	if err := api.run(api.mount()); err != nil {
		slog.Error("Server failed to start", "error", err)
		os.Exit(1)
	}
}
