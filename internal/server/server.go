package server

import (
	"net/http"
	"time"

	"github.com/CS50X-RGB/payments/internal/logger"
	"github.com/CS50X-RGB/payments/internal/middleware"
)

func New(port string) *http.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})
	log := logger.New()

	return &http.Server{
		Addr:         ":" + port,
		Handler:      middleware.RequestID(middleware.Logging(log)(mux)),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}
