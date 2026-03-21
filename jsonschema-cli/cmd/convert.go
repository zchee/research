package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/go-json-experiment/json"
	"github.com/go-json-experiment/json/jsontext"
	"github.com/spf13/cobra"

	"github.com/zchee/research/jsonschema-cli/infer"
)

var convertCmd = &cobra.Command{
	Use:   "convert [file]",
	Short: "Convert a JSON file to a JSON Schema",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var in io.Reader = os.Stdin
		if len(args) > 0 {
			f, err := os.Open(args[0])
			if err != nil {
				return fmt.Errorf("failed to open file: %w", err)
			}
			defer f.Close()
			in = f
		}

		b, err := io.ReadAll(in)
		if err != nil {
			return fmt.Errorf("failed to read input: %w", err)
		}

		var v any
		if err := json.Unmarshal(b, &v); err != nil {
			return fmt.Errorf("failed to parse JSON: %w", err)
		}

		schema := infer.Infer(v)
		schema.Schema = "https://json-schema.org/draft/2020-12/schema"

		out, err := json.Marshal(schema, jsontext.WithIndent("  "))
		if err != nil {
			return fmt.Errorf("failed to marshal schema: %w", err)
		}
		cmd.Println(string(out))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(convertCmd)
}
