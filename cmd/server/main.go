package main

import (
	"flag"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/med4ka/phishscan/server"
)

// main starts the HTTP API server.
func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "alamat dengar HTTP")
	dataDir := flag.String("data-dir", "data", "folder data (configs, eval, dataset)")
	allowOrigin := flag.String("allow-origin", "http://localhost:3000", "origin dashboard yang diizinkan")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	api, err := server.New(server.Config{DataDir: *dataDir, AllowOrigin: *allowOrigin, Logger: logger})
	if err != nil {
		logger.Error("gagal menyiapkan server", "error", err)
		os.Exit(1)
	}

	srv := &http.Server{
		Addr:         *addr,
		Handler:      api.Handler(),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
		ErrorLog:     slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}
	logger.Info("phishscan server listen", "addr", *addr, "data_dir", *dataDir, "allow_origin", *allowOrigin)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server berhenti", "error", err)
		os.Exit(1)
	}
}
