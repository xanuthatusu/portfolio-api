package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"

	"github.com/xanuthatusu/portfolio-api/internal/config"
	"github.com/xanuthatusu/portfolio-api/internal/db"
)

func run(ctx context.Context, w io.Writer, args []string) error {
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()

	logger := slog.Default()

	config, err := config.NewConfig(logger)
	if err != nil {
		return err
	}

	if len(args) < 2 {
		return fmt.Errorf("missing subcommand: migrate up or migrate down")
	}

	direction := args[1]
	if direction != "up" && direction != "down" {
		return fmt.Errorf("invalid direction: %s, must be up or down", direction)
	}

	db := db.NewDatabase(logger, config)

	return db.Migrate(direction)
}

func main() {
	if err := run(context.Background(), os.Stdout, os.Args); err != nil {
		slog.Error("error running cmd", "error", err)
		os.Exit(1)
	}
}
