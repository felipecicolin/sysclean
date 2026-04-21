package tui

import (
	"github.com/charmbracelet/bubbles/table"
	"github.com/felip/sysclean/internal/report"
	"github.com/felip/sysclean/internal/rules"
)

func (m *Model) refreshTable() {
	rows := []table.Row{}
	for _, finding := range m.visibleFindings() {
		rows = append(rows, table.Row{string(finding.Risk), string(finding.Category), report.FormatBytes(finding.SizeBytes), finding.Path})
	}
	m.table.SetRows(rows)
}

func (m Model) visibleFindings() []rules.Finding {
	if m.filter == "" {
		return m.report.Findings
	}
	filtered := []rules.Finding{}
	for _, finding := range m.report.Findings {
		if finding.Risk == m.filter {
			filtered = append(filtered, finding)
		}
	}
	return filtered
}

func (m Model) selectedFinding() (rules.Finding, bool) {
	findings := m.visibleFindings()
	if len(findings) == 0 {
		return rules.Finding{}, false
	}
	index := m.table.Cursor()
	if index >= len(findings) {
		index = len(findings) - 1
	}
	return findings[index], true
}
