package main

import (
	"os"

	"github.com/hibiken/asynq"
	"github.com/rs/zerolog"

	"portfolio-api/internal/config"
	"portfolio-api/internal/job"
)

func main() {
	logger := zerolog.New(os.Stdout).With().Timestamp().Logger()

	cfg, err := config.Load()
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to load config")
	}

	redisOpt := asynq.RedisClientOpt{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	}

	srv := asynq.NewServer(redisOpt, asynq.Config{
		Concurrency: 10,
		Queues: map[string]int{
			"default":  6,
			"critical": 3,
			"low":      1,
		},
	})

	mux := asynq.NewServeMux()
	handlers := job.NewHandlers(logger)
	job.RegisterHandlers(mux, handlers)

	logger.Info().Msg("starting job worker")
	if err := srv.Run(mux); err != nil {
		logger.Fatal().Err(err).Msg("worker failed")
	}
}
