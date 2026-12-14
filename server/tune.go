package server

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"time"

	"github.com/med4ka/phishscan/eval"
)

// tuneRequest is the POST /api/eval/tune body; split is accepted and ignored.
type tuneRequest struct {
	Config       string          `json:"config"`
	ConfigInline json.RawMessage `json:"config_inline"`
	Split        string          `json:"split"`
}

// tuneResponse is the POST /api/eval/tune answer for the tune split.
type tuneResponse struct {
	Split       string            `json:"split"`
	Config      configRef         `json:"config"`
	Rows        int               `json:"rows"`
	DatasetRows int               `json:"dataset_rows"`
	ElapsedMS   int64             `json:"elapsed_ms"`
	Strict      eval.Metric       `json:"strict"`
	Lenient     eval.Metric       `json:"lenient"`
	ByFeature   []eval.FeatureRow `json:"by_feature"`
	ScoreHist   map[string][]int  `json:"score_hist"`
}

// tuneDataset loads the dataset CSV once and keeps it for later requests.
func (s *Server) tuneDataset() (*eval.Dataset, error) {
	s.datasetOnce.Do(func() {
		s.dataset, s.datasetErr = eval.LoadDataset(filepath.Join(s.dataDir, "dataset.csv"))
	})
	return s.dataset, s.datasetErr
}

// handleEvalTune scores the tune split live without writing files or returning URLs.
func (s *Server) handleEvalTune(w http.ResponseWriter, r *http.Request) {
	var req tuneRequest
	if !decodeBody(w, r, &req) {
		return
	}
	cfg, name, err := s.resolveConfig(req.Config, req.ConfigInline)
	if err != nil {
		writeConfigError(w, err)
		return
	}
	ds, err := s.tuneDataset()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "gagal memuat dataset: "+err.Error())
		return
	}

	start := time.Now()
	report, err := ds.Compute(name, "tune", cfg, false)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, tuneResponse{
		Split:       report.Split,
		Config:      newConfigRef(name, cfg),
		Rows:        ds.Rows("tune"),
		DatasetRows: ds.Len(),
		ElapsedMS:   time.Since(start).Milliseconds(),
		Strict:      report.Metrics.Strict,
		Lenient:     report.Metrics.Lenient,
		ByFeature:   report.ByFeature,
		ScoreHist:   report.ScoreHist,
	})
}
