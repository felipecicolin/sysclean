package application

import (
	"context"

	"github.com/felip/sysclean/internal/report"
	"github.com/felip/sysclean/internal/scan"
	"github.com/felip/sysclean/internal/tui"
)

type TUIRunner func(tui.Model) error

type scannerRunner interface {
	Run(context.Context, scan.Options, chan<- scan.Event) (report.Report, error)
}

type Deps struct {
	Scanner  scannerRunner
	RunTUI   TUIRunner
	LookPath func(string) (string, error)
}
