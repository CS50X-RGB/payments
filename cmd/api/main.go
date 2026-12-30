package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/CS50X-RGB/payments/internal/config"
	"github.com/CS50X-RGB/payments/internal/server"
)

func main() {
	cfg := config.Load()

	srv := server.New(cfg.HTTPPort)

	go func() {
		log.Printf("HTTP server listening on port %s", cfg.HTTPPort)

		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server failed : %v", err)
		}
	}()

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	<-ctx.Done()

	log.Printf("Shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Graceful shutdown failed %v", err)
	}

	log.Printf("Server stopped")
}
