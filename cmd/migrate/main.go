package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/pressly/goose/v3"
	"github.com/shun-ideguchi/hls-mini-platform/internal/config"
	"github.com/shun-ideguchi/hls-mini-platform/internal/database"
)

const defaultMigrationDir = "db/migrations"

func main() {
	if len(os.Args) < 2 {
		log.Fatalf("usage: go run ./cmd/migrate [up|down|status|redo|reset]")
	}

	cfg := config.Load()

	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatalf("set goose dialect: %v", err)
	}

	db, err := database.OpenPostgres(cfg.PostgresDSN())
	if err != nil {
		log.Fatalf("database connection error: %v", err)
	}
	defer db.Close()

	command := os.Args[1]

	if err := run(command, db); err != nil {
		log.Fatalf("goose %s failed: %v", command, err)
	}
}

func run(command string, db *sql.DB) error {
	switch command {
	case "up":
		return goose.Up(db, defaultMigrationDir)
	case "down":
		return goose.Down(db, defaultMigrationDir)
	case "status":
		return goose.Status(db, defaultMigrationDir)
	case "redo":
		return goose.Redo(db, defaultMigrationDir)
	case "reset":
		return goose.Reset(db, defaultMigrationDir)
	default:
		return fmt.Errorf("unsupported command: %s", command)
	}
}
