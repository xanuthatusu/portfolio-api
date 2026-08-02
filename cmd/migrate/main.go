package main

import (
	"context"
	"embed"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	"github.com/xanuthatusu/portfolio-api/internal/config"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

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

	logger.Info("migrating...", "direction", direction)

	// databaseDSN := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=require", config.DbHost, config.DbPort, config.DbUser, config.DbPassword, config.DbName)
	databaseDSN := fmt.Sprintf("pgx5://%s:%s@%s:%d/%s?sslmode=require",
		config.DbUser,
		config.DbPassword,
		config.DbHost,
		config.DbPort,
		config.DbName)
	logger.Info("databaseDSN", "databaseDSN", databaseDSN)

	src, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		return err
	}

	m, err := migrate.NewWithSourceInstance("iofs", src, databaseDSN)
	if err != nil {
		return err
	}

	switch direction {
	case "up":
		err = m.Up()
	case "down":
		err = m.Down()
	}
	if err != nil && err != migrate.ErrNoChange {
		return err
	}

	// db, err := pgx.Connect(ctx, databaseDSN)
	// if err != nil {
	// 	return err
	// }
	// defer db.Close(ctx)

	return nil
}

func main() {
	if err := run(context.Background(), os.Stdout, os.Args); err != nil {
		slog.Error("error running cmd", "error", err)
		os.Exit(1)
	}
}
