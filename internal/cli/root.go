package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var version = "dev"
var dataDir string

// Execute runs the Balkan DevOps CLI.
func Execute() error {
	root := newRootCommand()
	return root.Execute()
}

func newRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "balkan",
		Short:         "Standalone DevOps audit agents for local and CI workflows",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.PersistentFlags().StringVar(&dataDir, "data", defaultDataDir(), "data directory for saved audit runs")
	root.AddCommand(newAuditCommand())
	root.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintf(cmd.OutOrStdout(), "balkan %s\n", version)
		},
	})

	return root
}

func defaultDataDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ".balkan"
	}
	return filepath.Join(home, ".balkan")
}

func Version() string {
	return version
}
