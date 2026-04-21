package application

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/felip/sysclean/internal/tui"
)

func runBubbleTea(model tui.Model) error {
	_, err := newProgram(model).Run()
	return err
}

type teaProgram interface {
	Run() (tea.Model, error)
}

var newProgram = newBubbleTeaProgram

func newBubbleTeaProgram(model tui.Model) teaProgram {
	return tea.NewProgram(model, tea.WithAltScreen())
}
