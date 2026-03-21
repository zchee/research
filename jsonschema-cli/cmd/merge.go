package cmd

import (
	"fmt"
	"os"

	"github.com/go-json-experiment/json"
	"github.com/go-json-experiment/json/jsontext"
	"github.com/google/jsonschema-go/jsonschema"
	"github.com/spf13/cobra"

	"github.com/zchee/research/jsonschema-cli/infer"
)

var mergeCmd = &cobra.Command{
	Use:   "merge [file1] [file2]...",
	Short: "Merge multiple JSON Schema files into one",
	Args:  cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		var merged *jsonschema.Schema

		for _, file := range args {
			b, err := os.ReadFile(file)
			if err != nil {
				return fmt.Errorf("failed to read file %s: %w", file, err)
			}

			var schema jsonschema.Schema
			if err := json.Unmarshal(b, &schema); err != nil {
				return fmt.Errorf("failed to parse schema from %s: %w", file, err)
			}

			if merged == nil {
				merged = &schema
			} else {
				merged = infer.Merge(merged, &schema)
			}
		}

		if merged != nil {
			merged.Schema = "https://json-schema.org/draft/2020-12/schema"
			out, err := json.Marshal(merged, jsontext.WithIndent("  "))
			if err != nil {
				return fmt.Errorf("failed to marshal merged schema: %w", err)
			}
			cmd.Println(string(out))
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(mergeCmd)
}
