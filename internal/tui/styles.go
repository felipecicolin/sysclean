package tui

import "github.com/charmbracelet/lipgloss"

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("42"))
	frameStyle = lipgloss.NewStyle().Padding(1, 2)
)

func appFrame(content string) string {
	return frameStyle.Render(content)
}
