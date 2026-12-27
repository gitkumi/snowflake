// Snowflake generates opinionated Go web applications.
//
// Create a project by answering questions:
//
//	snowflake new
//
// Or by passing flags:
//
//	snowflake run acme -d postgres
//
// Read the docs at https://snowflake.zerousers.com.
package main

import (
	"fmt"
	"os"

	"github.com/gitkumi/snowflake/internal/command/run"
	"github.com/gitkumi/snowflake/internal/command/tui"
	"github.com/gitkumi/snowflake/internal/command/version"
	"github.com/spf13/cobra"
)

func main() {
	cmd := &cobra.Command{
		Use:   "snowflake",
		Short: "Snowflake is an opinionated Go web application generator.",
		// main prints the error; the usage text would bury it.
		SilenceErrors: true,
		SilenceUsage:  true,
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}

	cmd.Root().CompletionOptions.DisableDefaultCmd = true
	cmd.AddCommand(run.Command())
	cmd.AddCommand(tui.Command())
	cmd.AddCommand(version.Command())

	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "snowflake:", err)
		os.Exit(1)
	}
}
