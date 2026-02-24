package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bkucharz/rick-and-morty-api/internal/handlers"
	"github.com/bkucharz/rick-and-morty-api/internal/rickmorty"
	"github.com/bkucharz/rick-and-morty-api/internal/service"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	host := os.Getenv("HOST")

	addr := host + ":" + port
	apiClient, err := rickmorty.NewHTTPClient("", nil)
	if err != nil {
		log.Fatalf("failed to create rickandmorty client: %v", err)
	}

	searchService := service.NewSearchService(apiClient)
	searchHandler := handlers.NewSearchHandler(searchService)
	topPairsService := service.NewTopPairsService(apiClient)
	topPairsHandler := handlers.NewTopPairsHandler(topPairsService)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handlers.HealthHandler)
	mux.HandleFunc("GET /search", searchHandler)
	mux.HandleFunc("GET /top-pairs", topPairsHandler)

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("server listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server failed: %v", err)
		}
	}()

	gracefulShutdown(srv)
}

func gracefulShutdown(server *http.Server) {
	ctx, _ := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	<-ctx.Done()
	log.Print("shutting down server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatal(err)
	}
}
