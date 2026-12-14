package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/med4ka/phishscan/engine"
)

// usage is the Indonesian CLI help text shown to users.
const usage = `phishscan - detektor phishing berbasis heuristik URL

Pemakaian:
  phishscan scan <url> [--config path] [--blacklist path]
                              pindai URL, cetak Result (skor, label, findings)
  phishscan parse <url>       normalisasi URL dan cetak ParsedURL sebagai JSON
  phishscan features <url>    jalankan semua fitur terdaftar, cetak []Finding
  phishscan dataset inspect <csv>
                              tampilkan kolom, contoh baris, jumlah, dan nilai unik
  phishscan dataset build --src <csv> --url-col <nama> --label-col <nama>
                          --phish-value <v> --legit-value <v> [opsi]
                              bangun data/dataset.csv + data/dataset.meta.json
  phishscan eval --dataset <csv> --split tune|test|all --name <nama> [opsi]
                              hitung metrik, tulis data/eval/<nama>.json
  phishscan tune --dataset <csv> --name <nama> [opsi]
                              cari bobot dan threshold di split tune
  phishscan ablate --dataset <csv> --split tune --config <path> --name <nama>
                              matikan tiap fitur dan ukur selisih metrik
  phishscan report --dir data/eval --out docs/results-summary.md
                              rangkum semua JSON evaluasi jadi satu Markdown

Opsi scan:
  --config path      file config JSON (default: config bawaan)
  --blacklist path   file domain blacklist, satu entri per baris ('#' = komentar)

Contoh:
  phishscan scan "http://bca-verifikasi-akun.xyz/login"
  phishscan scan "http://evil.com/login" --blacklist blacklist.txt
  phishscan parse "http://google.com@evil.com"
  phishscan features "http://google.com@evil.com/login"`

// main dispatches the CLI and exits non-zero on error.
func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "phishscan:", err)
		os.Exit(1)
	}
}

// run executes the subcommand given in args.
func run(args []string) error {
	if len(args) == 0 {
		return errors.New("perintah tidak diberikan\n\n" + usage)
	}

	switch cmd := args[0]; cmd {
	case "scan":
		return scan(args[1:])
	case "parse":
		if len(args) != 2 {
			return fmt.Errorf("perintah parse butuh tepat satu URL\n\n%s", usage)
		}
		return parse(args[1])
	case "features":
		if len(args) != 2 {
			return fmt.Errorf("perintah features butuh tepat satu URL\n\n%s", usage)
		}
		return features(args[1])
	case "eval":
		return evalCommand(args[1:])
	case "tune":
		return tuneCommand(args[1:])
	case "ablate":
		return ablateCommand(args[1:])
	case "report":
		return reportCommand(args[1:])
	case "dataset":
		return datasetCommand(args[1:])
	case "help", "-h", "--help":
		fmt.Println(usage)
		return nil
	default:
		return fmt.Errorf("perintah %q tidak dikenal\n\n%s", cmd, usage)
	}
}

// scan runs one URL through the engine and prints the Result as JSON.
func scan(args []string) error {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	configPath := fs.String("config", "", "path config JSON")
	blacklistPath := fs.String("blacklist", "", "path file blacklist")

	// flag stops at the first positional argument, so keep re-parsing the rest after each URL.
	var url string
	rest := args
	for {
		if err := fs.Parse(rest); err != nil {
			return fmt.Errorf("opsi scan tidak valid: %w\n\n%s", err, usage)
		}
		if fs.NArg() == 0 {
			break
		}
		if url != "" {
			return fmt.Errorf("perintah scan butuh tepat satu URL\n\n%s", usage)
		}
		url = fs.Arg(0)
		rest = fs.Args()[1:]
	}
	if url == "" {
		return fmt.Errorf("perintah scan butuh tepat satu URL\n\n%s", usage)
	}

	cfg, err := loadConfig(*configPath)
	if err != nil {
		return err
	}
	if *blacklistPath != "" {
		entries, err := readBlacklist(*blacklistPath)
		if err != nil {
			return err
		}
		// CLI entries are appended so an explicit flag never silently drops config entries.
		cfg.Blacklist = append(append([]string{}, cfg.Blacklist...), entries...)
	}

	result, err := engine.Analyze(url, cfg)
	if err != nil {
		return err
	}
	return printJSON(result)
}

// loadConfig returns the default config, or the file at path when one is given.
func loadConfig(path string) (engine.Config, error) {
	if path == "" {
		return engine.DefaultConfig()
	}
	return engine.LoadConfig(path)
}

// readBlacklist reads one domain per line, skipping blank lines and '#' comments.
func readBlacklist(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("baca blacklist %q: %w", path, err)
	}
	defer file.Close()

	var entries []string
	scanner := bufio.NewScanner(file)
	for line := 1; scanner.Scan(); line++ {
		entry := strings.TrimSpace(scanner.Text())
		if entry == "" || strings.HasPrefix(entry, "#") {
			continue
		}
		entries = append(entries, strings.ToLower(entry))
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("baca blacklist %q: %w", path, err)
	}
	return entries, nil
}

// parse prints the normalized ParsedURL as JSON.
func parse(raw string) error {
	p, err := engine.Parse(raw)
	if err != nil {
		return err
	}
	return printJSON(p)
}

// features runs every registered feature with the default config and prints JSON.
func features(raw string) error {
	p, err := engine.Parse(raw)
	if err != nil {
		return err
	}

	cfg, err := engine.DefaultConfig()
	if err != nil {
		return err
	}

	return printJSON(engine.RunFeatures(p, cfg))
}

// printJSON writes v as indented JSON to stdout.
func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false) // keep unicode hosts readable instead of \uXXXX
	if err := enc.Encode(v); err != nil {
		return fmt.Errorf("encode JSON: %w", err)
	}
	return nil
}
