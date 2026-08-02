package db

import (
	"context"
	"embed"
	"fmt"
	"log/slog"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/xanuthatusu/portfolio-api/internal/config"
	"github.com/xanuthatusu/portfolio-api/internal/sqlc"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

type Database struct {
	logger  *slog.Logger
	config  *config.Config
	Pool    *pgxpool.Pool
	Queries *sqlc.Queries
}

func NewDatabase(logger *slog.Logger, config *config.Config) *Database {
	return &Database{
		logger: logger,
		config: config,
	}
}

func (d *Database) Connect(ctx context.Context) error {
	connectionURL := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=require",
		d.config.DbUser, d.config.DbPassword, d.config.DbHost, d.config.DbPort, d.config.DbName)

	pool, err := pgxpool.New(ctx, connectionURL)
	if err != nil {
		return fmt.Errorf("creating pgx pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return fmt.Errorf("pinging db: %w", err)
	}

	d.logger.Info("connected to db",
		"host", d.config.DbHost,
		"user", d.config.DbUser)

	d.Pool = pool
	d.Queries = sqlc.New(pool)
	return nil
}

func (d *Database) Close() {
	if d.Pool != nil {
		d.logger.Info("closing pgx pool")
		d.Pool.Close()
	}
}

func (d *Database) Migrate(direction string) error {
	connectionURL := fmt.Sprintf("pgx5://%s:%s@%s:%d/%s?sslmode=require",
		d.config.DbUser, d.config.DbPassword, d.config.DbHost, d.config.DbPort, d.config.DbName)

	src, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		return err
	}

	m, err := migrate.NewWithSourceInstance("iofs", src, connectionURL)
	if err != nil {
		return err
	}

	d.logger.Info("migrating", "direction", direction)

	switch direction {
	case "up":
		err = m.Up()
	case "down":
		err = m.Down()
	}
	if err != nil && err != migrate.ErrNoChange {
		return err
	}

	d.logger.Info("migrated", "status", "success", "direction", direction)
	return nil
}
