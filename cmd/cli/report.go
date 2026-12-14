package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/med4ka/phishscan/eval"
	"github.com/med4ka/phishscan/tune"
)

// reportCommand parses the flags and writes the Markdown results summary.
func reportCommand(args []string) error {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	dir := fs.String("dir", "data/eval", "folder berisi JSON evaluasi")
	out := fs.String("out", "docs/results-summary.md", "file Markdown keluaran")

	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("opsi report tidak valid: %w", err)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("argumen tak dikenal: %s", strings.Join(fs.Args(), " "))
	}

	text, err := buildSummary(*dir)
	if err != nil {
		return err
	}
	if err := os.WriteFile(*out, []byte(text), 0o644); err != nil {
		return fmt.Errorf("tulis %q: %w", *out, err)
	}
	fmt.Fprintf(os.Stdout, "ringkasan ditulis ke %s\n", *out)
	return nil
}

// summaryData holds every report read from the eval directory.
type summaryData struct {
	runs      []eval.Report
	searches  []tune.Report
	ablations []eval.AblationReport
}

// buildSummary reads every JSON in dir and renders the Markdown summary.
func buildSummary(dir string) (string, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return "", err
	}
	if len(files) == 0 {
		return "", fmt.Errorf("tidak ada JSON di %q", dir)
	}
	sort.Strings(files)

	var data summaryData
	for _, path := range files {
		raw, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("baca %q: %w", path, err)
		}
		var keys map[string]json.RawMessage
		if err := json.Unmarshal(raw, &keys); err != nil {
			return "", fmt.Errorf("urai %q: %w", path, err)
		}
		switch {
		case keys["cv_summary"] != nil:
			var rep tune.Report
			if err := json.Unmarshal(raw, &rep); err != nil {
				return "", fmt.Errorf("urai %q: %w", path, err)
			}
			data.searches = append(data.searches, rep)
		case keys["by_slice"] != nil:
			var rep eval.Report
			if err := json.Unmarshal(raw, &rep); err != nil {
				return "", fmt.Errorf("urai %q: %w", path, err)
			}
			data.runs = append(data.runs, rep)
		case keys["full"] != nil:
			var rep eval.AblationReport
			if err := json.Unmarshal(raw, &rep); err != nil {
				return "", fmt.Errorf("urai %q: %w", path, err)
			}
			data.ablations = append(data.ablations, rep)
		}
	}
	slices.SortFunc(data.runs, func(a, b eval.Report) int { return strings.Compare(a.Name, b.Name) })
	slices.SortFunc(data.searches, func(a, b tune.Report) int { return strings.Compare(a.Name, b.Name) })
	slices.SortFunc(data.ablations, func(a, b eval.AblationReport) int { return strings.Compare(a.Name, b.Name) })

	var b strings.Builder
	b.WriteString("# Ringkasan hasil phishscan\n\n")
	b.WriteString("Dibangkitkan otomatis oleh `phishscan report` dari `data/eval/*.json`. ")
	b.WriteString("Jangan disunting manual; jalankan ulang perintah untuk memperbarui.\n")
	b.WriteString("\nPositif = phishing. Strict memakai `threshold_phishing`, lenient memakai `threshold_suspicious`.\n")
	b.WriteString("Interval yang ditampilkan adalah Wilson 95%. Tanda `-` berarti berkas run itu dibuat\n")
	b.WriteString("sebelum interval ditambahkan, jadi batasnya tidak tersimpan.\n")

	writeRunList(&b, data.runs)
	writeMetricTable(&b, "## Metrik strict", data.runs, true)
	writeMetricTable(&b, "## Metrik lenient", data.runs, false)
	writeSlices(&b, data.runs)
	writeFeatures(&b, data.runs)
	writeHistogram(&b, data.runs)
	writeSearches(&b, data.searches)
	writeAblations(&b, data.ablations)
	return b.String(), nil
}

// fmtCI renders one Wilson estimate with its bounds, or a dash when the run predates them.
func fmtCI(v eval.Interval) string {
	if v.Estimate == 0 && v.Low == 0 && v.High == 0 {
		return "-"
	}
	return fmt.Sprintf("%.4f [%.4f, %.4f]", v.Estimate, v.Low, v.High)
}

// writeRunList writes the run name, split, and config table.
func writeRunList(b *strings.Builder, runs []eval.Report) {
	b.WriteString("\n## Daftar run\n\n")
	b.WriteString("| Run | Split | Config | Disabled |\n|---|---|---|---|\n")
	for _, run := range runs {
		disabled := "-"
		if len(run.Config.Disabled) > 0 {
			disabled = strings.Join(run.Config.Disabled, ", ")
		}
		scope := run.Config.KeywordScope
		if scope == "" {
			scope = "-"
		}
		b.WriteString(fmt.Sprintf("| %s | %s | v%d %s thr %d/%d | %s |\n",
			run.Name, run.Split, run.Config.Version, scope,
			run.Config.ThresholdSuspicious, run.Config.ThresholdPhishing, disabled))
	}
}

// writeMetricTable writes one metric table for strict or lenient mode.
func writeMetricTable(b *strings.Builder, title string, runs []eval.Report, strict bool) {
	b.WriteString("\n" + title + "\n\n")
	b.WriteString("| Run | TP | FP | TN | FN | Precision | Recall | F1 | FPR |\n|---|---|---|---|---|---|---|---|---|\n")
	for _, run := range runs {
		m := run.Metrics.Lenient
		if strict {
			m = run.Metrics.Strict
		}
		b.WriteString(fmt.Sprintf("| %s | %d | %d | %d | %d | %s | %s | %.4f | %s |\n",
			run.Name, m.TP, m.FP, m.TN, m.FN,
			fmtCI(m.CI.Precision), fmtCI(m.CI.Recall), m.F1, fmtCI(m.CI.FPR)))
	}
}

// writeSlices writes the per-source confusion tables.
func writeSlices(b *strings.Builder, runs []eval.Report) {
	b.WriteString("\n## Irisan per source\n\n")
	b.WriteString("| Run | Source | Sintetis | Baris | strict TP/FP/TN/FN | lenient TP/FP/TN/FN |\n|---|---|---|---|---|---|\n")
	for _, run := range runs {
		for _, s := range run.BySlice {
			b.WriteString(fmt.Sprintf("| %s | %s | %t | %d | %d/%d/%d/%d | %d/%d/%d/%d |\n",
				run.Name, s.Source, s.Synthetic, s.Rows,
				s.Strict.TP, s.Strict.FP, s.Strict.TN, s.Strict.FN,
				s.Lenient.TP, s.Lenient.FP, s.Lenient.TN, s.Lenient.FN))
		}
	}
}

// writeFeatures writes one feature table per distinct feature signature.
func writeFeatures(b *strings.Builder, runs []eval.Report) {
	b.WriteString("\n## Statistik per fitur\n")
	groups := map[string][]string{}
	var order []string
	for _, run := range runs {
		key, _ := json.Marshal(run.ByFeature)
		if _, ok := groups[string(key)]; !ok {
			order = append(order, string(key))
		}
		groups[string(key)] = append(groups[string(key)], run.Name)
	}
	for _, key := range order {
		var rows []eval.FeatureRow
		if err := json.Unmarshal([]byte(key), &rows); err != nil {
			continue
		}
		b.WriteString("\nBerlaku untuk: " + strings.Join(groups[key], ", ") + "\n\n")
		b.WriteString("| Fitur | phishing | legit | precision | coverage |\n|---|---|---|---|---|\n")
		for _, row := range rows {
			b.WriteString(fmt.Sprintf("| %s | %d | %d | %.4f | %.4f |\n",
				row.ID, row.Phishing, row.Legit, row.Precision, row.Coverage))
		}
	}
}

// writeHistogram writes one score histogram table per distinct run.
func writeHistogram(b *strings.Builder, runs []eval.Report) {
	b.WriteString("\n## Histogram skor\n\n")
	b.WriteString("| Run | 0-9 | 10-19 | 20-29 | 30-39 | 40-49 | 50-59 | 60-69 | 70-79 | 80-89 | 90-100 |\n")
	b.WriteString("|---|---|---|---|---|---|---|---|---|---|---|\n")
	for _, run := range runs {
		for _, label := range []string{"phishing", "legit"} {
			bins := run.ScoreHist[label]
			b.WriteString(fmt.Sprintf("| %s (%s) |", run.Name, label))
			for i := 0; i < 10; i++ {
				count := 0
				if i < len(bins) {
					count = bins[i]
				}
				b.WriteString(fmt.Sprintf(" %d |", count))
			}
			b.WriteString("\n")
		}
	}
}

// writeSearches writes the cross-validation tuning results.
func writeSearches(b *strings.Builder, searches []tune.Report) {
	b.WriteString("\n## Hasil tuning cross-validation\n")
	if len(searches) == 0 {
		b.WriteString("\nTidak ada berkas `*.search.json`.\n")
		return
	}
	for _, rep := range searches {
		b.WriteString(fmt.Sprintf("\n### %s\n\n", rep.Name))
		b.WriteString(fmt.Sprintf("Seed %d, %d fold, %d restart, max FPR %.4f, %d baris tune.\n\n",
			rep.Seed, rep.Folds, rep.Restarts, rep.MaxFPR, rep.TuneRows))
		b.WriteString("| Fold | Baris latih | Baris validasi | Threshold | F1 | Recall | FPR |\n|---|---|---|---|---|---|---|\n")
		for _, fold := range rep.CV {
			b.WriteString(fmt.Sprintf("| %d | %d | %d | %d/%d | %.4f | %.4f | %.4f |\n",
				fold.Fold, fold.TrainRows, fold.ValRows, fold.Suspicious, fold.Phishing,
				fold.F1, fold.Recall, fold.FPR))
		}
		cv := rep.CVSummary
		b.WriteString(fmt.Sprintf("\nCV: F1 %.4f +/- %.4f, recall %.4f +/- %.4f, FPR %.4f +/- %.4f.\n\n",
			cv.F1Mean, cv.F1Std, cv.RecallMean, cv.RecallStd, cv.FPRMean, cv.FPRStd))
		b.WriteString("| Model | TP | FP | TN | FN | Precision | Recall | F1 | FPR |\n|---|---|---|---|---|---|---|---|---|\n")
		for _, row := range []struct {
			name string
			m    tune.Metrics
		}{{"baseline", rep.Final.Baseline}, {"tuned", rep.Final.Tuned}} {
			b.WriteString(fmt.Sprintf("| %s | %d | %d | %d | %d | %.4f | %.4f | %.4f | %.4f |\n",
				row.name, row.m.TP, row.m.FP, row.m.TN, row.m.FN,
				row.m.Precision, row.m.Recall, row.m.F1, row.m.FPR))
		}
		b.WriteString(fmt.Sprintf("\nBobot akhir: suspicious %d, phishing %d, layak %t.\n",
			rep.Final.Suspicious, rep.Final.Phishing, rep.Final.Feasible))
	}
}

// writeAblations writes the per-feature ablation tables.
func writeAblations(b *strings.Builder, ablations []eval.AblationReport) {
	b.WriteString("\n## Ablasi fitur\n")
	if len(ablations) == 0 {
		b.WriteString("\nTidak ada berkas `*.ablation.json`.\n")
		return
	}
	for _, rep := range ablations {
		full := rep.Full
		b.WriteString(fmt.Sprintf("\n### %s\n\n", rep.Name))
		b.WriteString(fmt.Sprintf("Config penuh: F1 %.4f, recall %.4f, FPR %.4f.\n\n", full.F1, full.Recall, full.FPR))
		b.WriteString("| Fitur | TP | FP | TN | FN | F1 | dF1 | dRecall | dFPR |\n|---|---|---|---|---|---|---|---|---|\n")
		for _, row := range rep.Rows {
			m := row.Metrics
			b.WriteString(fmt.Sprintf("| %s | %d | %d | %d | %d | %.4f | %+.4f | %+.4f | %+.4f |\n",
				row.ID, m.TP, m.FP, m.TN, m.FN, m.F1, row.DeltaF1, row.DeltaRecall, row.DeltaFPR))
		}
	}
}
