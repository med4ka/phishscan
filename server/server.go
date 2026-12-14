// Package server serves the phishscan HTTP API over local JSON files.
//
// The server never makes outbound network requests and never opens the analysed URL.
package server

import (
	"log/slog"
	"net/http"
	"sync"

	"github.com/med4ka/phishscan/eval"
)

// Config holds the runtime paths and CORS origin for the server.
type Config struct {
	DataDir     string
	AllowOrigin string
	Logger      *slog.Logger
}

// Server is the phishscan HTTP API.
type Server struct {
	dataDir     string
	allowOrigin string
	log         *slog.Logger
	mux         *http.ServeMux
	cache       evalCache
	datasetOnce sync.Once
	dataset     *eval.Dataset
	datasetErr  error
}

// New builds the API server with its routes and middleware.
func New(cfg Config) (*Server, error) {
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}
	s := &Server{
		dataDir:     cfg.DataDir,
		allowOrigin: cfg.AllowOrigin,
		log:         logger,
		mux:         http.NewServeMux(),
		cache:       evalCache{entries: map[string]cacheEntry{}},
	}
	s.routes()
	return s, nil
}

// Handler returns the fully wrapped HTTP handler.
func (s *Server) Handler() http.Handler {
	return s.recoverPanic(s.logRequests(s.commonHeaders(s.mux)))
}

// routes registers every API path on the mux.
func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("POST /api/scan", s.handleScan)
	s.mux.HandleFunc("GET /api/configs", s.handleConfigList)
	s.mux.HandleFunc("GET /api/configs/{name}", s.handleConfigGet)
	s.mux.HandleFunc("POST /api/configs", s.handleConfigCreate)
	s.mux.HandleFunc("GET /api/eval/runs", s.handleEvalRuns)
	s.mux.HandleFunc("GET /api/eval/runs/{name}", s.handleEvalRun)
	s.mux.HandleFunc("GET /api/eval/runs/{name}/errors", s.handleEvalErrors)
	s.mux.HandleFunc("GET /api/eval/search/{name}", s.handleEvalRelated(".search.json", "hasil search tidak ada"))
	s.mux.HandleFunc("GET /api/eval/ablation/{name}", s.handleEvalRelated(".ablation.json", "hasil ablasi tidak ada"))
	s.mux.HandleFunc("GET /api/dataset/meta", s.handleDatasetMeta)
	s.mux.HandleFunc("POST /api/eval/tune", s.handleEvalTune)
	s.mux.HandleFunc("/", s.handleNotFound)
}

// handleHealth reports that the process is alive.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleNotFound answers any unmatched path with a JSON 404.
func (s *Server) handleNotFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotFound, "endpoint tidak ditemukan")
}
