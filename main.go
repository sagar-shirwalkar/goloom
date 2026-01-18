package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		log.Fatal(err)
	}
}

// run is separated for testability (Increases coverage)
func run(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("goloom", flag.ContinueOnError)
	inputFlag := fs.String("in", "", "Input JSON schema file path")
	outputFlag := fs.String("out", "", "Output Go file path (optional)")

	// Silence usage print on error during tests
	fs.SetOutput(io.Discard)

	if err := fs.Parse(args); err != nil {
		return err
	}

	if *inputFlag == "" {
		return fmt.Errorf("GoLoom: Please provide an input file using -in schema.json")
	}

	// 1. Read JSON
	jsonFile, err := os.Open(*inputFlag)
	if err != nil {
		return fmt.Errorf("GoLoom: Failed to open %s: %w", *inputFlag, err)
	}
	defer jsonFile.Close()

	byteValue, _ := io.ReadAll(jsonFile)

	var schema Schema
	if err := json.Unmarshal(byteValue, &schema); err != nil {
		return fmt.Errorf("GoLoom: Invalid JSON format: %w", err)
	}

	// 2. Generate Code
	code, err := Generate(&schema)
	if err != nil {
		// Log warning but don't fail hard if it's just formatting
		fmt.Fprintf(stdout, "Warning: Output may be unformatted due to errors: %v\n", err)
		if !strings.Contains(err.Error(), "formatting failed") {
			return fmt.Errorf("GoLoom: Generation failed: %w", err)
		}
	}

	// 3. Determine Output Path
	dest := *outputFlag
	if dest == "" {
		base := filepath.Base(*inputFlag)
		ext := filepath.Ext(base)
		dest = strings.TrimSuffix(base, ext) + ".go"
	}

	// 4. Write File
	if err := os.WriteFile(dest, code, 0644); err != nil {
		return fmt.Errorf("GoLoom: Failed to write file: %w", err)
	}

	fmt.Fprintf(stdout, "GoLoom: Weaved %s -> %s\n", *inputFlag, dest)
	return nil
}
