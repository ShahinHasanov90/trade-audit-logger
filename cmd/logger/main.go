package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/trade-audit-logger/internal/handler"
	"github.com/trade-audit-logger/internal/store"
)

// Config holds the server configuration.
type Config struct {
	Port     string
	LogLevel string
	DataDir  string
}

// LoadConfig loads configuration from environment variables with defaults.
func LoadConfig() Config {
	cfg := Config{
		Port:     "8080",
		LogLevel: "info",
		DataDir:  "./data",
	}

	if port := os.Getenv("PORT"); port != "" {
		cfg.Port = port
	}
	if level := os.Getenv("LOG_LEVEL"); level != "" {
		cfg.LogLevel = level
	}
	if dir := os.Getenv("DATA_DIR"); dir != "" {
		cfg.DataDir = dir
	}

	return cfg
}

func main() {
	cfg := LoadConfig()

	logStore := store.NewLogStore()

	writeHandler := handler.NewWriteHandler(logStore)
	queryHandler := handler.NewQueryHandler(logStore)
	verifyHandler := handler.NewVerifyHandler(logStore)
	exportHandler := handler.NewExportHandler(logStore)

	mux := http.NewServeMux()

	// Write endpoint.
	mux.Handle("/api/v1/events", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			writeHandler.ServeHTTP(w, r)
		case http.MethodGet:
			queryHandler.ServeHTTP(w, r)
		default:
			http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		}
	}))

	// Entity-specific query.
	mux.Handle("/api/v1/events/entity/", queryHandler)

	// Verification endpoint.
	mux.Handle("/api/v1/verify", verifyHandler)

	// Export endpoint.
	mux.Handle("/api/v1/export", exportHandler)

	// Health check.
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"ok","entries":%d}`, logStore.Len())
	})

	addr := ":" + cfg.Port
	log.Printf("Trade Audit Logger starting on %s (data_dir=%s, log_level=%s)", addr, cfg.DataDir, cfg.LogLevel)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
