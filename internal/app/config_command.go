package application

import (
	"io"

	"github.com/spf13/cobra"
)

func newConfigCommand(out io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "config",
		Short: "Show configuration status",
		RunE: func(_ *cobra.Command, _ []string) error {
			return writeLine(out, "config: defaults only")
		},
	}
}
