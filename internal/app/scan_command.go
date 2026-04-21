package application

import (
	"context"
	"io"

	"github.com/felip/sysclean/internal/report"
	"github.com/felip/sysclean/internal/rules"
	"github.com/felip/sysclean/internal/scan"
	"github.com/spf13/cobra"
)

func newScanCommand(deps Deps, out io.Writer) *cobra.Command {
	var target string
	var profile string
	var jsonOutput bool
	var outputPath string
	cmd := &cobra.Command{
		Use:   "scan",
		Short: "Run a read-only cleanup diagnostic scan",
		RunE: func(_ *cobra.Command, _ []string) error {
			return runScanCommand(deps, out, scanCommandOptions{
				target:     target,
				profile:    profile,
				jsonOutput: jsonOutput,
				outputPath: outputPath,
			})
		},
	}
	cmd.Flags().StringVar(&target, "target", "all", "scan target: windows, wsl, or all")
	cmd.Flags().StringVar(&profile, "profile", string(rules.ProfileBroad), "scan profile: broad, dev, or downloads")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "print JSON report")
	cmd.Flags().StringVar(&outputPath, "output", "", "write JSON report to a file")
	return cmd
}

type scanCommandOptions struct {
	target     string
	profile    string
	jsonOutput bool
	outputPath string
}

func runScanCommand(deps Deps, out io.Writer, opts scanCommandOptions) error {
	result, err := deps.Scanner.Run(context.Background(), scan.Options{Target: opts.target, Profile: rules.Profile(opts.profile)}, nil)
	if err != nil {
		return err
	}
	if opts.outputPath != "" {
		if err := report.WriteJSONFile(opts.outputPath, result); err != nil {
			return err
		}
	}
	if opts.jsonOutput {
		return report.WriteJSON(out, result)
	}
	return writeLine(out, report.FormatTable(result))
}
