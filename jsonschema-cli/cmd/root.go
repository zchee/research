// Package cmd implements the command-line interface for jsonschema-cli.
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "jsonschema-cli",
	Short: "A CLI to work with JSON Schemas",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
