package main

import (
	"log"
	"net/http"
	"time"

	storageadapter "github.com/shun-ideguchi/hls-mini-platform/internal/adapter/storage"
	"github.com/shun-ideguchi/hls-mini-platform/internal/config"
	"github.com/shun-ideguchi/hls-mini-platform/internal/database"
	"github.com/shun-ideguchi/hls-mini-platform/internal/handler"
	"github.com/shun-ideguchi/hls-mini-platform/internal/repository/postgres"
	"github.com/shun-ideguchi/hls-mini-platform/internal/routes"
	"github.com/shun-ideguchi/hls-mini-platform/internal/usecase"
)

func main() {
	cfg := config.Load()
	db, err := database.OpenPostgres(cfg.PostgresDSN())
	if err != nil {
		log.Fatalf("database connection error: %v", err)
	}
	defer db.Close()

	videoRepository := postgres.NewVideoRepository(db)
	jobRepository := postgres.NewTranscodeJobRepository(db)
	fileStorage := storageadapter.NewLocalFileStorage(cfg.InputDir)
	uploader := usecase.NewUploadVideoService(videoRepository, jobRepository, fileStorage)
	videoHandler := handler.NewVideoHandler(uploader)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           routes.NewRouter(videoHandler, cfg.OutputDir),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("api listening on :%s", cfg.Port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
