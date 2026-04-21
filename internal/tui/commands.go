package tui

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/felip/sysclean/internal/report"
	"github.com/felip/sysclean/internal/scan"
)

func startScanCmd(runner Runner, opts scan.Options) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithCancel(context.Background())
		events := make(chan scan.Event, 32)
		done := make(chan scanDoneMsg, 1)
		go func() {
			defer cancel()
			defer close(events)
			result, err := runner.Run(ctx, opts, events)
			done <- scanDoneMsg{report: result, err: err}
			close(done)
		}()
		return scanStartedMsg{events: events, done: done, cancel: cancel}
	}
}

func waitScanCmd(events <-chan scan.Event, done <-chan scanDoneMsg) tea.Cmd {
	return func() tea.Msg {
		select {
		case event, ok := <-events:
			if ok {
				return scanEventMsg(event)
			}
		case result := <-done:
			return result
		}
		return <-done
	}
}

func exportStatus(exporter Exporter, path string, r report.Report) string {
	if err := exporter(path, r); err != nil {
		return "export failed: " + err.Error()
	}
	return "exported: " + path
}
