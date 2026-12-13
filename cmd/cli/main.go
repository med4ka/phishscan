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
  phishscan parse <url>    normalisasi URL dan cetak ParsedURL sebagai JSON

Contoh:
  phishscan parse "http://google.com@evil.com"`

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

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false) // biar host unicode terbaca, bukan \uXXXX
	if err := enc.Encode(p); err != nil {
		return fmt.Errorf("encode JSON: %w", err)
	}
	return nil
}
