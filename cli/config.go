package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/yoanbernabeu/grepai/config"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Check the project configuration",
}

var configValidateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate the project configuration file",
	Long: `Validate .grepai/config.yaml of the current project and list every problem found.

Checked: options the file does not know (misspelled, or written by a newer
grepai version), values outside the ones an option accepts, and the ranges of
the numeric options. Every command except init refuses to run on an invalid
configuration and prints the same list; this command shows it without
starting anything else.`,
	Args: cobra.NoArgs,
	RunE: runConfigValidate,
}

func init() {
	configCmd.AddCommand(configValidateCmd)
	rootCmd.AddCommand(configCmd)
}

func runConfigValidate(cmd *cobra.Command, args []string) error {
	projectRoot, err := config.FindProjectRoot()
	if err != nil {
		return err
	}

	if _, err := config.Load(projectRoot); err != nil {
		return err
	}

	fmt.Printf("Configuration is valid: %s\n", config.GetConfigPath(projectRoot))

	return nil
}
