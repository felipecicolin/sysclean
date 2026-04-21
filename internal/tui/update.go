package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/felip/sysclean/internal/rules"
	"github.com/felip/sysclean/internal/scan"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch typed := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = typed.Width
		m.height = typed.Height
		return m, nil
	case tea.KeyMsg:
		return m.handleKey(typed)
	case scanStartedMsg:
		m.events = typed.events
		m.done = typed.done
		m.cancel = typed.cancel
		m.screen = ScreenScanning
		return m, waitScanCmd(m.events, m.done)
	case scanEventMsg:
		m.applyScanEvent(scan.Event(typed))
		return m, waitScanCmd(m.events, m.done)
	case scanDoneMsg:
		m.cancel = nil
		m.events = nil
		m.done = nil
		m.report = typed.report
		m.errText = errorText(typed.err)
		m.progress = m.report.Summary.TotalFindings
		m.screen = ScreenResults
		m.refreshTable()
		return m, nil
	default:
		return m, nil
	}
}

func (m Model) handleKey(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "ctrl+c", "q":
		if m.cancel != nil {
			m.cancel()
		}
		return m, tea.Quit
	case "esc":
		return m.handleEscape()
	case "up":
		m.move(-1)
		return m, nil
	case "down":
		m.move(1)
		return m, nil
	case "tab":
		if m.screen == ScreenResults {
			m.cycleFilter()
			m.refreshTable()
		}
		return m, nil
	case "e":
		if m.screen == ScreenResults {
			m.status = exportStatus(m.exporter, m.exportPath, m.report)
		}
		return m, nil
	case "enter":
		return m.handleEnter()
	default:
		if m.screen == ScreenResults {
			var cmd tea.Cmd
			m.table, cmd = m.table.Update(key)
			return m, cmd
		}
		return m, nil
	}
}

func (m Model) handleEscape() (tea.Model, tea.Cmd) {
	switch m.screen {
	case ScreenProfile:
		m.screen = ScreenHome
	case ScreenResults:
		m.screen = ScreenHome
	case ScreenDetail:
		m.screen = ScreenResults
	case ScreenScanning:
		if m.cancel != nil {
			m.cancel()
		}
		m.screen = ScreenHome
	}
	return m, nil
}

func (m Model) handleEnter() (tea.Model, tea.Cmd) {
	switch m.screen {
	case ScreenHome:
		m.screen = ScreenProfile
		return m, nil
	case ScreenProfile:
		return m, startScanCmd(m.runner, scan.Options{Target: m.targets[m.targetIndex], Profile: m.profiles[m.profileIndex]})
	case ScreenResults:
		if len(m.visibleFindings()) > 0 {
			m.screen = ScreenDetail
		}
		return m, nil
	case ScreenDetail:
		m.screen = ScreenResults
		return m, nil
	default:
		return m, nil
	}
}

func (m *Model) move(delta int) {
	switch m.screen {
	case ScreenHome:
		m.targetIndex = clamp(m.targetIndex+delta, len(m.targets))
	case ScreenProfile:
		m.profileIndex = clamp(m.profileIndex+delta, len(m.profiles))
	case ScreenResults:
		m.table.MoveDown(delta)
	}
}

func (m *Model) cycleFilter() {
	switch m.filter {
	case "":
		m.filter = rules.RiskManual
	case rules.RiskManual:
		m.filter = rules.RiskAttention
	case rules.RiskAttention:
		m.filter = rules.RiskSafe
	default:
		m.filter = ""
	}
}

func (m *Model) applyScanEvent(event scan.Event) {
	switch event.Kind {
	case scan.EventRoot:
		m.currentPath = event.Path
	case scan.EventVisited:
		m.progress++
		m.currentPath = event.Path
	case scan.EventFinding:
		m.status = "finding: " + event.Finding.Path
	case scan.EventError:
		m.errText = event.Err.Error()
	}
}
