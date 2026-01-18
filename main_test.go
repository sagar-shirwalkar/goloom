package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// -----------------------------------------------------------------------------
// Integration Test (Core Generator Logic)
// -----------------------------------------------------------------------------

func TestEndToEnd(t *testing.T) {
	wd, _ := os.Getwd()
	jsonPath := filepath.Join(wd, "testdata", "schema.json")
	expectedPath := filepath.Join(wd, "testdata", "expected.go")

	byteValue, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatalf("Failed to read test json: %v", err)
	}

	var schema Schema
	if err := json.Unmarshal(byteValue, &schema); err != nil {
		t.Fatalf("Failed to unmarshal json: %v", err)
	}

	generatedBytes, err := Generate(&schema)
	if err != nil {
		t.Fatalf("Generate() failed: %v", err)
	}

	generatedStr := normalize(string(generatedBytes))
	expectedStr := normalize(readFile(t, expectedPath))

	if generatedStr != expectedStr {
		t.Errorf("Generated code mismatch.\n\nEXPECTED:\n%s\n\nACTUAL:\n%s",
			expectedStr, generatedStr)
	}
}

// -----------------------------------------------------------------------------
// CLI Test (main.go coverage)
// -----------------------------------------------------------------------------

func TestRun_CLI(t *testing.T) {
	// Setup temp directory
	tmpDir := t.TempDir()

	// Create a dummy schema file
	schemaPath := filepath.Join(tmpDir, "schema.json")
	outputPath := filepath.Join(tmpDir, "output.go")

	schemaContent := `{ "package": "test", "structs": [{ "name": "A", "fields": [{"name":"B", "type":"int", "json_name":"b"}] }] }`
	if err := os.WriteFile(schemaPath, []byte(schemaContent), 0644); err != nil {
		t.Fatalf("Failed to write temp schema: %v", err)
	}

	// Run with valid arguments
	var outBuf bytes.Buffer
	err := run([]string{"-in", schemaPath, "-out", outputPath}, &outBuf)
	if err != nil {
		t.Fatalf("run() failed: %v", err)
	}

	// Verify output file exists
	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		t.Error("Output file was not created")
	}

	// Verify stdout message
	if !strings.Contains(outBuf.String(), "Weaved") {
		t.Errorf("Expected success message, got: %s", outBuf.String())
	}
}

func TestRun_CLI_Errors(t *testing.T) {
	var outBuf bytes.Buffer

	// Missing args
	if err := run([]string{}, &outBuf); err == nil {
		t.Error("Expected error for missing flags, got nil")
	}

	// Missing input file
	if err := run([]string{"-in", "non_existent.json"}, &outBuf); err == nil {
		t.Error("Expected error for non-existent file, got nil")
	}

	// Invalid JSON
	tmpDir := t.TempDir()
	badJsonPath := filepath.Join(tmpDir, "bad.json")
	os.WriteFile(badJsonPath, []byte("{ bad json "), 0644)
	if err := run([]string{"-in", badJsonPath}, &outBuf); err == nil {
		t.Error("Expected error for bad json, got nil")
	}
}

// -----------------------------------------------------------------------------
// Unit Tests (Features)
// -----------------------------------------------------------------------------

func TestGeneratorFormattingError(t *testing.T) {
	badSchema := &Schema{
		Package: "test",
		Structs: []StructDef{
			{
				Name: "BadStruct",
				Fields: []FieldDef{
					{Name: "Field2", Type: "map[string"},
				},
			},
		},
	}
	_, err := Generate(badSchema)
	if err == nil {
		t.Error("Expected error due to invalid Go syntax, got nil")
	} else if !strings.Contains(err.Error(), "formatting failed") {
		t.Errorf("Expected formatting error, got: %v", err)
	}
}

func TestFieldNameLogic(t *testing.T) {
	schema := &Schema{
		Package: "test",
		Structs: []StructDef{
			{
				Name: "Test",
				Fields: []FieldDef{
					// Case 1: Has Tags -> Lowercase
					{Name: "TagField", Type: "int", GoBoilr: []string{"get"}},
					// Case 2: No Tags, No Private -> Uppercase
					{Name: "PublicField", Type: "int"},
					// Case 3: No Tags, Private=true -> Lowercase
					{Name: "ManualPrivate", Type: "int", Private: true},
				},
			},
		},
	}

	bytes, err := Generate(schema)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	code := string(bytes)

	if !strings.Contains(code, "tagField") {
		t.Error("Expected 'TagField' to become 'tagField' (private)")
	}
	if !strings.Contains(code, "PublicField") {
		t.Error("Expected 'PublicField' to remain 'PublicField' (public)")
	}
	if !strings.Contains(code, "manualPrivate") {
		t.Error("Expected 'ManualPrivate' to become 'manualPrivate' (private)")
	}
}

// -----------------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------------

func readFile(t *testing.T, path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("Failed to read %s: %v", path, err)
	}
	return string(b)
}

func normalize(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.TrimSpace(s)
}
