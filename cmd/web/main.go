package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	internal "snippetbox.lowsound.dev/internal"
	model "snippetbox.lowsound.dev/models"
)

func main() {
	dsn := flag.String("dsn", os.Getenv("dsn"), "PG data source")

	addr := flag.String("addr", ":4000", "HTTP Network Address")
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level:     slog.LevelDebug,
		AddSource: true,
	}))
	pool, err := pgxpool.New(context.Background(), *dsn)
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	templateCache, err := newTemplateCache()

	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	app := &internal.Application{
		Logger:        logger,
		Snippets:      &model.SnippetModel{DB: pool},
		TemplateCache: templateCache,
	}

	routes := Router(app)

	logger.Info("starting server", "addr", *addr)
	err = http.ListenAndServe(*addr, routes())
	logger.Error(err.Error())
	os.Exit(1)
}
