package main

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"time"

	"github.com/xanuthatusu/portfolio-api/internal/config"
	"github.com/xanuthatusu/portfolio-api/internal/db"
	"github.com/xanuthatusu/portfolio-api/internal/server"
)

func run(ctx context.Context, w io.Writer, args []string) error {
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()

	logger := slog.Default()
	logger.Info("Starting portfolio API")

	config, err := config.NewConfig(logger)
	if err != nil {
		return err
	}

	database := db.NewDatabase(logger, config)
	if err := database.Connect(ctx); err != nil {
		return err
	}
	defer database.Close()

	handler := server.NewServer(
		logger,
		config,
		database.Queries,
	)

	httpServer := &http.Server{
		Addr:    net.JoinHostPort(config.HttpHost, strconv.Itoa(config.HttpPort)),
		Handler: handler,
	}

	go func() {
		logger.Info("listening...", "addr", httpServer.Addr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("error listening and serving", "error", err)
		}
	}()

	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer wg.Done()
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			logger.Error("error during graceful shutdown", "error", err)
		}
	}()

	wg.Wait()
	return nil
}

func main() {
	logger := slog.Default()

	ctx := context.Background()
	if err := run(ctx, os.Stdout, os.Args); err != nil {
		logger.Error("error running cmd", "error", err)
		os.Exit(1)
	}
}
