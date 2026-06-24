package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/sahil7194/ecom/internal/env"
)

func main() {

	ctx := context.Background()
	cfg := config{
		addr: ":8080",
		db: dbConfig{
			// dsn: "postgresql://postgres:King%407194@localhost/ecom?statusColor=686B6F&env=local&name=Ecom&tLSMode=0&usePrivateKey=false&safeModeLevel=0&advancedSafeModeLevel=0&driverVersion=0&lazyload=false",
			dsn: env.GetString("GOOSE_DBSTRING", "host=localhost user=postgres password=King@7194 dbname=ecom sslmode=disable"),
		},
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	slog.SetDefault(logger)

	//databse
	conn, err := pgx.Connect(ctx, cfg.db.dsn)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		panic(err)
		// os.Exit(1)

	}
	defer conn.Close(ctx)

	logger.Info("connected to databse", "dsn", cfg.db.dsn)
	api := application{
		config: cfg,
		db:     conn,
	}

	if err := api.run(api.mount()); err != nil {

		slog.Error("server has failed to start", "error", err)
		os.Exit(1)
	}
}
