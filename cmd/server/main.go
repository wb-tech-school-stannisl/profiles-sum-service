package main

import (
	"context"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"syscall"
	"time"

	"sum-service/internal/handler"
	"sum-service/internal/service"
)

func main() {
	// Initialize service
	svc := service.NewSumService()
	h := handler.NewSumHandler(svc)

	// Create main server with pprof
	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("POST /api/v1/sum", h.Sum)
	mux.HandleFunc("POST /api/v1/sum/batch", h.BatchSum)
	mux.HandleFunc("GET /health", h.Health)
	mux.HandleFunc("GET /metrics", h.Metrics)

	// pprof routes (exposed on separate port in production)
	mux.HandleFunc("/debug/pprof/", http.DefaultServeMux.ServeHTTP)

	// Server with timeouts
	server := &http.Server{
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	// Start pprof server on separate port
	pprofServer := &http.Server{
		Addr:    "localhost:6061",
		Handler: http.DefaultServeMux,
	}

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		log.Println("Shutting down servers...")

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			log.Printf("Server shutdown error: %v", err)
		}

		pprofServer.Shutdown(ctx)
	}()

	// Start servers
	go func() {
		log.Println("Starting pprof server on :6061")
		if err := pprofServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("pprof server error: %v", err)
		}
	}()

	log.Println("Starting HTTP server on :8080")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
	}

	log.Println("Servers stopped")
}