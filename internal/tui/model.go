package tui

import (
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/felip/sysclean/internal/report"
	"github.com/felip/sysclean/internal/rules"
)

func NewModel(runner Runner) Model {
	return NewModelWithExporter(runner, report.WriteJSONFile)
}

func NewModelWithExporter(runner Runner, exporter Exporter) Model {
	t := table.New(
		table.WithColumns([]table.Column{
			{Title: "Risk", Width: 10},
			{Title: "Category", Width: 12},
			{Title: "Size", Width: 10},
			{Title: "Path", Width: 48},
		}),
		table.WithFocused(true),
		table.WithHeight(10),
	)
	return Model{
		runner:     runner,
		exporter:   exporter,
		screen:     ScreenHome,
		targets:    []string{"windows", "wsl", "all"},
		profiles:   []rules.Profile{rules.ProfileBroad, rules.ProfileDev, rules.ProfileDownloads},
		width:      96,
		height:     28,
		table:      t,
		exportPath: "sysclean-report.json",
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}
