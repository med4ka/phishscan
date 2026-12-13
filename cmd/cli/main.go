package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/med4ka/phishscan/engine"
)

const usage = `phishscan - detektor phishing berbasis heuristik URL

Pemakaian:
  phishscan parse <url>       normalisasi URL dan cetak ParsedURL sebagai JSON
  phishscan features <url>    jalankan semua fitur terdaftar, cetak []Finding

Contoh:
  phishscan parse "http://google.com@evil.com"
  phishscan features "http://google.com@evil.com/login"`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "phishscan:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("perintah tidak diberikan\n\n" + usage)
	}

	switch cmd := args[0]; cmd {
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
	case "help", "-h", "--help":
		fmt.Println(usage)
		return nil
	default:
		return fmt.Errorf("perintah %q tidak dikenal\n\n%s", cmd, usage)
	}
}

func parse(raw string) error {
	p, err := engine.Parse(raw)
	if err != nil {
		return err
	}
	return printJSON(p)
}

// features menjalankan registry fitur dengan DefaultConfig. Perintah sementara
// sampai digantikan `scan` yang juga menghitung skor dan label.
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

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false) // biar host unicode terbaca, bukan \uXXXX
	if err := enc.Encode(v); err != nil {
		return fmt.Errorf("encode JSON: %w", err)
	}
	return nil
}
