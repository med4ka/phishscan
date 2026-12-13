package main

import (
	"fmt"
	"os"

	"github.com/med4ka/phishscan/dataset"
)

// datasetCommand dispatches the dataset subcommands.
func datasetCommand(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("perintah dataset butuh subperintah: inspect, build\n\n%s", usage)
	}

	switch sub := args[0]; sub {
	case "inspect":
		if len(args) != 2 {
			return fmt.Errorf("pemakaian: phishscan dataset inspect <csv>")
		}
		file, err := os.Open(args[1])
		if err != nil {
			return fmt.Errorf("buka %q: %w", args[1], err)
		}
		defer file.Close()

		fmt.Printf("file: %s\n", args[1])
		if err := dataset.Inspect(file, os.Stdout); err != nil {
			return fmt.Errorf("inspect %q: %w", args[1], err)
		}
		return nil
	case "build":
		return fmt.Errorf("subperintah build belum tersedia")
	default:
		return fmt.Errorf("subperintah dataset %q tidak dikenal\n\n%s", sub, usage)
	}
}
