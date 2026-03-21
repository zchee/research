package infer

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/go-json-experiment/json"
	"github.com/go-json-experiment/json/jsontext"
	"github.com/google/jsonschema-go/jsonschema"
)

func TestInfer(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected *jsonschema.Schema
	}{
		{
			name:  "string",
			input: "hello",
			expected: &jsonschema.Schema{
				Type: "string",
			},
		},
		{
			name:  "integer",
			input: float64(123),
			expected: &jsonschema.Schema{
				Type: "integer",
			},
		},
		{
			name:  "number",
			input: float64(123.45),
			expected: &jsonschema.Schema{
				Type: "number",
			},
		},
		{
			name:  "boolean",
			input: true,
			expected: &jsonschema.Schema{
				Type: "boolean",
			},
		},
		{
			name:  "null",
			input: nil,
			expected: &jsonschema.Schema{
				Type: "null",
			},
		},
		{
			name: "object",
			input: map[string]any{
				"name": "Alice",
				"age":  float64(30),
			},
			expected: &jsonschema.Schema{
				Type: "object",
				Properties: map[string]*jsonschema.Schema{
					"name": {Type: "string"},
					"age":  {Type: "integer"},
				},
				Required: []string{"age", "name"},
			},
		},
		{
			name: "array of objects",
			input: []any{
				map[string]any{"id": float64(1), "name": "Alice"},
				map[string]any{"id": float64(2), "name": "Bob", "optional": "yes"},
			},
			expected: &jsonschema.Schema{
				Type: "array",
				Items: &jsonschema.Schema{
					Type: "object",
					Properties: map[string]*jsonschema.Schema{
						"id":       {Type: "integer"},
						"name":     {Type: "string"},
						"optional": {Type: "string"},
					},
					Required: []string{"id", "name"},
				},
			},
		},
		{
			name: "mixed types in array",
			input: []any{
				"string",
				float64(123),
			},
			expected: &jsonschema.Schema{
				Type: "array",
				Items: &jsonschema.Schema{
					Types: []string{"integer", "string"},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Infer(tt.input)
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("Infer() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestInfer_TestData(t *testing.T) {
	files, err := filepath.Glob("../testdata/*.json")
	if err != nil {
		t.Fatalf("failed to glob testdata: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("no test files found in ../testdata")
	}

	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			b, err := os.ReadFile(file)
			if err != nil {
				t.Fatalf("failed to read file: %v", err)
			}

			var v any
			if err := json.Unmarshal(b, &v); err != nil {
				t.Fatalf("failed to unmarshal json: %v", err)
			}

			schema := Infer(v)

			_, err = json.Marshal(schema, jsontext.WithIndent("  "))
			if err != nil {
				t.Errorf("failed to marshal inferred schema: %v", err)
			}
		})
	}
}
