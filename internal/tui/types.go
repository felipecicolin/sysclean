package tui

import (
	"context"

	"github.com/charmbracelet/bubbles/table"
	"github.com/felip/sysclean/internal/report"
	"github.com/felip/sysclean/internal/rules"
	"github.com/felip/sysclean/internal/scan"
)

type Runner interface {
	Run(context.Context, scan.Options, chan<- scan.Event) (report.Report, error)
}

type Exporter func(string, report.Report) error

type Screen string

const (
	ScreenHome     Screen = "home"
	ScreenProfile  Screen = "profile"
	ScreenScanning Screen = "scanning"
	ScreenResults  Screen = "results"
	ScreenDetail   Screen = "detail"
)

type Model struct {
	runner       Runner
	exporter     Exporter
	screen       Screen
	targets      []string
	profiles     []rules.Profile
	targetIndex  int
	profileIndex int
	width        int
	height       int
	progress     int
	currentPath  string
	errText      string
	status       string
	report       report.Report
	filter       rules.Risk
	table        table.Model
	events       <-chan scan.Event
	done         <-chan scanDoneMsg
	cancel       context.CancelFunc
	exportPath   string
}

type scanStartedMsg struct {
	events <-chan scan.Event
	done   <-chan scanDoneMsg
	cancel context.CancelFunc
}

type scanEventMsg scan.Event

type scanDoneMsg struct {
	report report.Report
	err    error
}
