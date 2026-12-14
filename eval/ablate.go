package eval

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/med4ka/phishscan/engine"
)

// AblationOptions is one ablation invocation.
type AblationOptions struct {
	Dataset    string
	Split      string
	ConfigPath string
	Name       string
	OutDir     string
}

// AblationRow compares one feature-off run with the full config.
type AblationRow struct {
	ID          string  `json:"id"`
	Metrics     Metric  `json:"metrics"`
	DeltaF1     float64 `json:"delta_f1"`
	DeltaRecall float64 `json:"delta_recall"`
	DeltaFPR    float64 `json:"delta_fpr"`
}

// AblationReport is written to data/eval/<name>.ablation.json.
type AblationReport struct {
	Name          string        `json:"name"`
	DatasetSHA256 string        `json:"dataset_sha256"`
	Config        engine.Config `json:"config"`
	Full          Metric        `json:"full"`
	Rows          []AblationRow `json:"rows"`
}

// Ablate recomputes strict metrics with each feature disabled and writes the report.
func Ablate(opts AblationOptions, w io.Writer) (AblationReport, error) {
	if opts.Split != "tune" {
		return AblationReport{}, fmt.Errorf("ablate hanya boleh split tune, bukan %q", opts.Split)
	}
	if opts.Name == "" {
		return AblationReport{}, errors.New("--name wajib diisi")
	}
	cfg, err := loadConfig(opts.ConfigPath)
	if err != nil {
		return AblationReport{}, err
	}
	data, err := os.ReadFile(opts.Dataset)
	if err != nil {
		return AblationReport{}, fmt.Errorf("baca dataset %q: %w", opts.Dataset, err)
	}
	rows, err := readDataset(data, "tune")
	if err != nil {
		return AblationReport{}, err
	}
	rows = mainRows(rows)

	report := AblationReport{
		Name:          opts.Name,
		DatasetSHA256: sha256Hex(data),
		Config:        cfg,
		Full:          strictMetric(rows, cfg),
	}
	for _, feature := range engine.Features {
		if feature.ID == "F10" {
			continue
		}
		off := cfg
		off.Disabled = append([]string{}, cfg.Disabled...)
		if !contains(off.Disabled, feature.ID) {
			off.Disabled = append(off.Disabled, feature.ID)
		}
		m := strictMetric(rows, off)
		report.Rows = append(report.Rows, AblationRow{
			ID:          feature.ID,
			Metrics:     m,
			DeltaF1:     round(m.F1 - report.Full.F1),
			DeltaRecall: round(m.Recall - report.Full.Recall),
			DeltaFPR:    round(m.FPR - report.Full.FPR),
		})
	}

	if err := writeAblation(opts, report); err != nil {
		return AblationReport{}, err
	}
	printAblation(w, opts, report)
	return report, nil
}

// strictMetric scores rows under one config and returns the strict confusion table.
func strictMetric(rows []record, cfg engine.Config) Metric {
	var m Metric
	for _, row := range rows {
		result, err := engine.Analyze(row.url, cfg)
		if err != nil {
			continue
		}
		addConfusion(&m.Confusion, row.label, result.Score, cfg.ThresholdPhishing)
	}
	m.fill()
	return m
}

// mainRows drops synthetic rows so ablation matches the headline tune metrics.
func mainRows(rows []record) []record {
	out := make([]record, 0, len(rows))
	for _, row := range rows {
		if !row.synthetic {
			out = append(out, row)
		}
	}
	return out
}

// contains reports whether xs has x.
func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

// writeAblation writes the indented ablation JSON under the chosen folder.
func writeAblation(opts AblationOptions, report AblationReport) error {
	dir := opts.OutDir
	if dir == "" {
		dir = filepath.Join("data", "eval")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("buat folder %q: %w", dir, err)
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("encode ablation: %w", err)
	}
	path := filepath.Join(dir, opts.Name+".ablation.json")
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("tulis %q: %w", path, err)
	}
	return nil
}

// printAblation writes the full-config metrics and every feature-off delta.
func printAblation(w io.Writer, opts AblationOptions, report AblationReport) {
	fmt.Fprintf(w, "ablate  : %s (split=tune)\n", report.Name)
	fmt.Fprintf(w, "dataset : sha256=%s\n", report.DatasetSHA256[:12])
	fmt.Fprintf(w, "config  : %s\n", opts.ConfigPath)
	fmt.Fprintf(w, "full    : TP%d FP%d TN%d FN%d  prec=%.4f recall=%.4f F1=%.4f FPR=%.4f\n",
		report.Full.TP, report.Full.FP, report.Full.TN, report.Full.FN,
		report.Full.Precision, report.Full.Recall, report.Full.F1, report.Full.FPR)

	fmt.Fprintln(w, "\nfitur  TP   FP   TN   FN   prec    recall  f1      fpr     dF1     dRecall  dFPR")
	for _, row := range report.Rows {
		m := row.Metrics
		fmt.Fprintf(w, "  %-4s %-4d %-4d %-4d %-4d %-7.4f %-7.4f %-7.4f %-7.4f %-7.4f %-8.4f %.4f\n",
			row.ID, m.TP, m.FP, m.TN, m.FN, m.Precision, m.Recall, m.F1, m.FPR,
			row.DeltaF1, row.DeltaRecall, row.DeltaFPR)
	}
}
