package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestConvertCmd(t *testing.T) {
	b := bytes.NewBufferString("")
	rootCmd.SetOut(b)
	rootCmd.SetArgs([]string{"convert", filepath.Join("..", "testdata", "users.json")})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("convert cmd failed: %v", err)
	}
	if b.Len() == 0 {
		t.Error("expected output from convert")
	}
}

func TestMergeCmd(t *testing.T) {
	schema1 := filepath.Join(t.TempDir(), "schema1.json")
	schema2 := filepath.Join(t.TempDir(), "schema2.json")

	os.WriteFile(schema1, []byte(`{"type": "object", "properties": {"a": {"type": "string"}}}`), 0644)
	os.WriteFile(schema2, []byte(`{"type": "object", "properties": {"b": {"type": "integer"}}}`), 0644)

	b := bytes.NewBufferString("")
	rootCmd.SetOut(b)
	rootCmd.SetArgs([]string{"merge", schema1, schema2})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("merge cmd failed: %v", err)
	}
	if b.Len() == 0 {
		t.Error("expected output from merge")
	}
}
