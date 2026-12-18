package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const version = "1.0.0"

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(v)
}

func run(args []string) error {
	// Accept (and validate) --lang en|pt|es anywhere; CLI output stays EN.
	filtered := []string{}
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" {
			if i+1 >= len(args) || (args[i+1] != "en" && args[i+1] != "pt" && args[i+1] != "es") {
				return fmt.Errorf("--lang must be en, pt or es")
			}
			i++
			continue
		}
		filtered = append(filtered, args[i])
	}
	args = filtered
	if len(args) == 0 {
		return fmt.Errorf("usage: ara1964 demo|balance <file.json>|grafico [path]|serve|--version")
	}
	switch args[0] {
	case "--version", "version":
		fmt.Printf("ara1964 %s\n", version)
	case "demo":
		res, err := plan(demoInput())
		if err != nil {
			return err
		}
		printJSON(res)
	case "balance":
		if len(args) < 2 {
			return fmt.Errorf("usage: ara1964 balance <file.json>")
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			return err
		}
		res, err := plan(in)
		if err != nil {
			return err
		}
		printJSON(res)
	case "grafico":
		path := "assets/grafico.svg"
		if len(args) > 1 {
			path = args[1]
		}
		return os.WriteFile(path, []byte(graficoSVG()), 0o644)
	case "serve":
		return serve()
	default:
		return fmt.Errorf("unknown command: %s", args[0])
	}
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
