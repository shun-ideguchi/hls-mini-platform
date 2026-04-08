package config

import (
	"fmt"
	"os"
)

type Config struct {
	AppEnv                    string
	Port                      string
	PostgresHost              string
	PostgresPort              string
	PostgresDB                string
	PostgresUser              string
	PostgresPassword          string
	InputDir                  string
	OutputDir                 string
	FFmpegBinary              string
	WorkerPollIntervalSeconds string
}

func Load() Config {
	return Config{
		AppEnv:                    getEnv("APP_ENV", "development"),
		Port:                      getEnv("APP_PORT", "8080"),
		PostgresHost:              getEnv("POSTGRES_HOST", "postgres"),
		PostgresPort:              getEnv("POSTGRES_PORT", "5432"),
		PostgresDB:                getEnv("POSTGRES_DB", "hls_platform"),
		PostgresUser:              getEnv("POSTGRES_USER", "hls_user"),
		PostgresPassword:          getEnv("POSTGRES_PASSWORD", "hls_password"),
		InputDir:                  getEnv("INPUT_DIR", "./storage/input"),
		OutputDir:                 getEnv("OUTPUT_DIR", "./storage/output"),
		FFmpegBinary:              getEnv("FFMPEG_BINARY", "ffmpeg"),
		WorkerPollIntervalSeconds: getEnv("WORKER_POLL_INTERVAL_SECONDS", "5"),
	}
}

func (c Config) PostgresDSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		c.PostgresHost,
		c.PostgresPort,
		c.PostgresUser,
		c.PostgresPassword,
		c.PostgresDB,
	)
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
