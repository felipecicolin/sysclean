package tui

import (
	"fmt"
	"strings"

	"github.com/felip/sysclean/internal/report"
	"github.com/felip/sysclean/internal/rules"
)

func (m Model) View() string {
	body := ""
	switch m.screen {
	case ScreenHome:
		body = m.renderPicker("Target", m.targets, m.targetIndex)
	case ScreenProfile:
		names := []string{string(rules.ProfileBroad), string(rules.ProfileDev), string(rules.ProfileDownloads)}
		body = m.renderPicker("Profile", names, m.profileIndex)
	case ScreenScanning:
		body = fmt.Sprintf("Scanning %s/%s\nVisited: %d\nCurrent: %s\n%s", m.targets[m.targetIndex], m.profiles[m.profileIndex], m.progress, m.currentPath, m.errText)
	case ScreenResults:
		body = fmt.Sprintf("Filter: %s  Findings: %d  %s\n%s", filterLabel(m.filter), len(m.visibleFindings()), m.status, m.table.View())
	case ScreenDetail:
		body = m.renderDetail()
	}
	return appFrame(titleStyle.Render("sysclean") + "\n\n" + body + "\n\nenter: select  tab: filter  e: export  esc: back  q: quit")
}

func (m Model) renderPicker(label string, values []string, selected int) string {
	lines := []string{label}
	for index, value := range values {
		cursor := "  "
		if index == selected {
			cursor = "> "
		}
		lines = append(lines, cursor+value)
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderDetail() string {
	finding, ok := m.selectedFinding()
	if !ok {
		return "No finding selected"
	}
	return fmt.Sprintf("%s\n%s\n%s\n%s", finding.Path, finding.Reason, finding.Suggestion, report.FormatBytes(finding.SizeBytes))
}

func filterLabel(risk rules.Risk) string {
	if risk == "" {
		return "all"
	}
	return string(risk)
}
