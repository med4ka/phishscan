package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/med4ka/phishscan/engine"
)

// defaultConfigName is the config used when a request names none.
const defaultConfigName = "final-v2"

// scanRequest is the POST /api/scan body.
type scanRequest struct {
	URL          string          `json:"url"`
	Config       string          `json:"config"`
	ConfigInline json.RawMessage `json:"config_inline"`
}

// scanResponse is the POST /api/scan answer.
type scanResponse struct {
	Result engine.Result    `json:"result"`
	Parsed engine.ParsedURL `json:"parsed"`
	Config configRef        `json:"config"`
}

// handleScan scores one URL with a named or inline config.
func (s *Server) handleScan(w http.ResponseWriter, r *http.Request) {
	var req scanRequest
	if !decodeBody(w, r, &req) {
		return
	}
	cfg, name, err := s.resolveConfig(req.Config, req.ConfigInline)
	if err != nil {
		writeConfigError(w, err)
		return
	}

	p, err := engine.Parse(req.URL)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	result, err := engine.Analyze(req.URL, cfg)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, scanResponse{
		Result: result,
		Parsed: p,
		Config: newConfigRef(name, cfg),
	})
}

// writeConfigError maps config resolution failures to a status and JSON error.
func writeConfigError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrBadName):
		writeError(w, http.StatusBadRequest, "nama config tidak valid")
	case errors.Is(err, ErrConfigNotFound):
		writeError(w, http.StatusBadRequest, "config tidak ditemukan")
	case errors.Is(err, engine.ErrInvalidConfig):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "gagal memuat config")
	}
}
