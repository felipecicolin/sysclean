package application

import (
	"io"
	"os/exec"

	"github.com/felip/sysclean/internal/scan"
	"github.com/felip/sysclean/internal/tui"
	"github.com/spf13/cobra"
)

type RootCommand struct {
	*cobra.Command
	deps Deps
}

func NewRootCommand(deps Deps, in io.Reader, out io.Writer, errOut io.Writer) *RootCommand {
	deps = withDefaults(deps)
	root := &RootCommand{deps: deps}
	cmd := &cobra.Command{
		Use:           "sysclean",
		Short:         "Interactive system cleanup diagnostics for Windows and WSL",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(_ *cobra.Command, _ []string) error {
			return deps.RunTUI(tui.NewModel(deps.Scanner))
		},
	}
	cmd.SetIn(in)
	cmd.SetOut(out)
	cmd.SetErr(errOut)
	cmd.AddCommand(newScanCommand(deps, out), newDoctorCommand(deps, out), newConfigCommand(out))
	root.Command = cmd
	return root
}

func (r *RootCommand) ExecuteWithArgs(args []string) error {
	r.SetArgs(args)
	return r.Execute()
}

func withDefaults(deps Deps) Deps {
	if deps.Scanner == nil {
		deps.Scanner = scan.New()
	}
	if deps.RunTUI == nil {
		deps.RunTUI = runBubbleTea
	}
	if deps.LookPath == nil {
		deps.LookPath = exec.LookPath
	}
	return deps
}

func defaultDeps() Deps {
	return Deps{Scanner: scan.New()}
}
