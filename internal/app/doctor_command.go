package application

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

func newDoctorCommand(deps Deps, out io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check local prerequisites",
		RunE: func(_ *cobra.Command, _ []string) error {
			for _, line := range DoctorLines(deps.LookPath) {
				if err := writeLine(out, line); err != nil {
					return err
				}
			}
			return nil
		},
	}
}

func DoctorLines(lookPath func(string) (string, error)) []string {
	lines := []string{}
	for _, tool := range []string{"go", "wsl.exe"} {
		if path, err := lookPath(tool); err == nil {
			lines = append(lines, fmt.Sprintf("[ok] %s: %s", tool, path))
		} else {
			lines = append(lines, fmt.Sprintf("[warn] %s: not found", tool))
		}
	}
	return lines
}
