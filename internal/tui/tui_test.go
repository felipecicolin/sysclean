package tui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/felip/sysclean/internal/report"
	"github.com/felip/sysclean/internal/rules"
	"github.com/felip/sysclean/internal/scan"
)

type fakeRunner struct {
	result report.Report
	err    error
	events []scan.Event
	opts   scan.Options
}

func (f *fakeRunner) Run(ctx context.Context, opts scan.Options, events chan<- scan.Event) (report.Report, error) {
	f.opts = opts
	for _, event := range f.events {
		select {
		case <-ctx.Done():
			return report.Report{}, ctx.Err()
		case events <- event:
		}
	}
	return f.result, f.err
}

func testReport() report.Report {
	now := time.Date(2026, 4, 20, 0, 0, 0, 0, time.UTC)
	return report.Build("all", rules.ProfileBroad, now, []rules.Finding{
		{Path: "manual.bin", SizeBytes: 300, Risk: rules.RiskManual, Category: rules.CategoryLarge, Reason: "large", Suggestion: "inspect"},
		{Path: "app.log", SizeBytes: 20, Risk: rules.RiskAttention, Category: rules.CategoryLog, Reason: "log", Suggestion: "review"},
		{Path: "cache.bin", SizeBytes: 10, Risk: rules.RiskSafe, Category: rules.CategoryCache, Reason: "cache", Suggestion: "review cache"},
	})
}

func TestModelBasicsAndNavigation(t *testing.T) {
	runner := &fakeRunner{result: testReport()}
	m := NewModelWithExporter(runner, func(_ string, _ report.Report) error {
		return nil
	})
	if m.Init() != nil {
		t.Fatal("Init should not start commands")
	}
	if !strings.Contains(m.View(), "Target") {
		t.Fatalf("home view missing target: %s", m.View())
	}
	model, cmd := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = model.(Model)
	if cmd != nil || m.width != 120 || m.height != 40 {
		t.Fatal("window size update failed")
	}
	model, cmd = m.Update(struct{}{})
	m = model.(Model)
	if cmd != nil {
		t.Fatal("unknown messages should not create commands")
	}
	model, cmd = m.Update(key("x"))
	m = model.(Model)
	if cmd != nil {
		t.Fatal("plain key on home should not create commands")
	}
	model, _ = m.Update(key("up"))
	m = model.(Model)
	if m.targetIndex != 0 {
		t.Fatal("target index should clamp at zero")
	}
	m.targetIndex = len(m.targets) - 1
	model, _ = m.Update(key("down"))
	m = model.(Model)
	if m.targetIndex != len(m.targets)-1 {
		t.Fatal("target index should clamp at end")
	}
	model, _ = m.Update(key("enter"))
	m = model.(Model)
	if m.screen != ScreenProfile || !strings.Contains(m.View(), "Profile") {
		t.Fatalf("expected profile screen, got %s", m.screen)
	}
	model, _ = m.Update(key("down"))
	m = model.(Model)
	if m.profileIndex != 1 {
		t.Fatal("profile did not move down")
	}
	model, _ = m.Update(key("esc"))
	m = model.(Model)
	if m.screen != ScreenHome {
		t.Fatal("escape from profile should return home")
	}
	model, _ = m.Update(key("enter"))
	m = model.(Model)
	model, _ = m.Update(key("down"))
	m = model.(Model)
	model, cmd = m.Update(key("enter"))
	m = model.(Model)
	if cmd == nil {
		t.Fatal("profile enter should start scan")
	}
	started := cmd().(scanStartedMsg)
	model, cmd = m.Update(started)
	m = model.(Model)
	if m.screen != ScreenScanning || cmd == nil || started.cancel == nil {
		t.Fatalf("scan did not start: screen=%s", m.screen)
	}
	started.cancel()
}

func TestScanMessagesResultsAndDetail(t *testing.T) {
	m := NewModelWithExporter(&fakeRunner{}, func(_ string, _ report.Report) error { return nil })
	cancelCalled := false
	model, cmd := m.Update(scanStartedMsg{
		events: make(chan scan.Event),
		done:   make(chan scanDoneMsg),
		cancel: func() { cancelCalled = true },
	})
	m = model.(Model)
	if m.screen != ScreenScanning || cmd == nil {
		t.Fatal("scanStartedMsg did not enter scanning")
	}
	for _, event := range []scan.Event{
		{Kind: scan.EventRoot, Path: "root"},
		{Kind: scan.EventVisited, Path: "root/app.log"},
		{Kind: scan.EventFinding, Finding: rules.Finding{Path: "root/app.log"}},
		{Kind: scan.EventError, Err: errors.New("denied")},
	} {
		model, _ = m.Update(scanEventMsg(event))
		m = model.(Model)
	}
	if m.progress != 1 || !strings.Contains(m.status, "root/app.log") || m.errText != "denied" {
		t.Fatalf("scan events not applied: %+v", m)
	}
	if !strings.Contains(m.View(), "Scanning") {
		t.Fatal("expected scanning view")
	}
	model, _ = m.Update(key("esc"))
	m = model.(Model)
	if !cancelCalled || m.screen != ScreenHome {
		t.Fatal("escape should cancel scan and return home")
	}
	cancelCalled = false
	m.screen = ScreenScanning
	m.cancel = func() { cancelCalled = true }
	model, cmd = m.Update(key("q"))
	m = model.(Model)
	if !cancelCalled || cmd == nil {
		t.Fatal("q should cancel scan and quit")
	}
	model, _ = m.Update(scanDoneMsg{report: testReport(), err: errors.New("done error")})
	m = model.(Model)
	if m.screen != ScreenResults || m.errText != "done error" || len(m.visibleFindings()) != 3 {
		t.Fatalf("scan done failed: %+v", m)
	}
	if !strings.Contains(m.View(), "Findings: 3") {
		t.Fatalf("bad results view: %s", m.View())
	}
	model, _ = m.Update(key("down"))
	m = model.(Model)
	model, _ = m.Update(key("up"))
	m = model.(Model)
	model, _ = m.Update(key("x"))
	m = model.(Model)
	for _, want := range []rules.Risk{rules.RiskManual, rules.RiskAttention, rules.RiskSafe, ""} {
		model, _ = m.Update(key("tab"))
		m = model.(Model)
		if m.filter != want {
			t.Fatalf("filter = %s, want %s", m.filter, want)
		}
	}
	model, _ = m.Update(key("e"))
	m = model.(Model)
	if !strings.Contains(m.status, "exported") {
		t.Fatalf("export did not succeed: %s", m.status)
	}
	m.exporter = func(string, report.Report) error { return errors.New("disk full") }
	model, _ = m.Update(key("e"))
	m = model.(Model)
	if !strings.Contains(m.status, "export failed") {
		t.Fatalf("export did not fail: %s", m.status)
	}
	m.table.SetCursor(2)
	m.filter = rules.RiskSafe
	if finding, ok := m.selectedFinding(); !ok || finding.Risk != rules.RiskSafe {
		t.Fatalf("selected finding with clamp failed: %+v %v", finding, ok)
	}
	m.filter = ""
	m.refreshTable()
	m.table.SetCursor(0)
	model, _ = m.Update(key("enter"))
	m = model.(Model)
	if m.screen != ScreenDetail || !strings.Contains(m.View(), "manual.bin") {
		t.Fatalf("expected detail screen: %s", m.View())
	}
	model, _ = m.Update(key("enter"))
	m = model.(Model)
	if m.screen != ScreenResults {
		t.Fatal("enter from detail should return results")
	}
	model, _ = m.Update(key("esc"))
	m = model.(Model)
	if m.screen != ScreenHome {
		t.Fatal("escape from results should return home")
	}
	m.screen = ScreenDetail
	model, _ = m.Update(key("esc"))
	m = model.(Model)
	if m.screen != ScreenResults {
		t.Fatal("escape from detail should return results")
	}
	m.screen = ScreenScanning
	model, _ = m.Update(key("enter"))
	m = model.(Model)
	if m.screen != ScreenScanning {
		t.Fatal("enter should not change scanning screen")
	}
}

func TestEmptyDetailExportAndWaitCommands(t *testing.T) {
	m := NewModel(&fakeRunner{})
	m.screen = ScreenDetail
	if !strings.Contains(m.View(), "No finding selected") {
		t.Fatalf("expected empty detail: %s", m.View())
	}
	if exportStatus(func(string, report.Report) error { return nil }, "x.json", report.Report{}) != "exported: x.json" {
		t.Fatal("bad export success")
	}
	if filterLabel("") != "all" || filterLabel(rules.RiskManual) != "manual" {
		t.Fatal("bad filter labels")
	}
	if errorText(nil) != "" || errorText(errors.New("x")) != "x" {
		t.Fatal("bad error text")
	}
	events := make(chan scan.Event, 1)
	done := make(chan scanDoneMsg, 1)
	events <- scan.Event{Kind: scan.EventRoot, Path: "root"}
	if msg := waitScanCmd(events, done)(); msg.(scanEventMsg).Path != "root" {
		t.Fatalf("bad event wait: %+v", msg)
	}
	done <- scanDoneMsg{report: testReport()}
	if msg := waitScanCmd(events, done)(); msg.(scanDoneMsg).report.Summary.TotalFindings != 3 {
		t.Fatalf("bad done wait: %+v", msg)
	}
	closedEvents := make(chan scan.Event)
	close(closedEvents)
	delayedDone := make(chan scanDoneMsg, 1)
	go func() {
		delayedDone <- scanDoneMsg{}
	}()
	if msg := waitScanCmd(closedEvents, delayedDone)(); msg.(scanDoneMsg).report.Summary.TotalFindings != 0 {
		t.Fatalf("bad closed wait: %+v", msg)
	}
}

func key(value string) tea.KeyMsg {
	switch value {
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	case "up":
		return tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "ctrl+c":
		return tea.KeyMsg{Type: tea.KeyCtrlC}
	default:
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(value)}
	}
}
