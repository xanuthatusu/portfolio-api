package config

import (
	"log/slog"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv     string
	LogLevel   string
	HttpHost   string
	HttpPort   int
	DbHost     string
	DbPort     int
	DbUser     string
	DbPassword string
	DbName     string
	JwtSecret  string
}

func getEnvWithDefault(key, defaultValue string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return defaultValue
}

// TODO: we should be able to pass in a file path of a config file (json, env, yaml)
// priority is: file > env > default
func NewConfig(logger *slog.Logger) (*Config, error) {
	if err := godotenv.Load(); err != nil {
		logger.Error("error loading .env file", "error", err)
		return nil, err
	}

	httpPort, err := strconv.Atoi(getEnvWithDefault("HTTP_PORT", "8080"))
	if err != nil {
		logger.Error("error converting HTTP_PORT to int", "error", err)
		return nil, err
	}

	dbPort, err := strconv.Atoi(getEnvWithDefault("DB_PORT", "5432"))
	if err != nil {
		logger.Error("error converting DB_PORT to int", "error", err)
		return nil, err
	}

	return &Config{
		AppEnv:     getEnvWithDefault("APP_ENV", "dev"),
		LogLevel:   getEnvWithDefault("LOG_LEVEL", "debug"),
		HttpHost:   getEnvWithDefault("HTTP_HOST", "localhost"),
		HttpPort:   httpPort,
		DbHost:     getEnvWithDefault("DB_HOST", "localhost"),
		DbPort:     dbPort,
		DbUser:     getEnvWithDefault("DB_USER", "postgres"),
		DbPassword: getEnvWithDefault("DB_PASSWORD", "postgres"),
		DbName:     getEnvWithDefault("DB_NAME", "general"),
		JwtSecret:  getEnvWithDefault("JWT_SECRET", ""),
	}, nil
}
