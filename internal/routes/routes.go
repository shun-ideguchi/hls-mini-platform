package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/shun-ideguchi/hls-mini-platform/internal/handler"
)

func NewRouter(videoHandler handler.VideoHandler, outputDir string) http.Handler {
	router := chi.NewRouter()
	hlsHandler := handler.NewHLSHandler(outputDir)
	playerHandler, err := handler.NewPlayerHandler()
	if err != nil {
		panic(err)
	}

	router.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	router.Get("/hls/{videoID}/{fileName}", hlsHandler.Serve)
	router.Get("/player/{videoID}", playerHandler.Show)

	router.Route("/api/v1", func(r chi.Router) {
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("hls-mini-platform api v1"))
		})
		r.Post("/videos", videoHandler.Upload)
	})

	return router
}
