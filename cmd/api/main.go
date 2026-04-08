package main

import (
	"log"
	"net/http"
	"time"

	"github.com/shun-ideguchi/hls-mini-platform/internal/config"
	"github.com/shun-ideguchi/hls-mini-platform/internal/routes"
)

func main() {
	cfg := config.Load()

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           routes.NewRouter(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("api listening on :%s", cfg.Port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
