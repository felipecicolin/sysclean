package application

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/felip/sysclean/internal/report"
	"github.com/felip/sysclean/internal/rules"
	"github.com/felip/sysclean/internal/scan"
	"github.com/felip/sysclean/internal/tui"
)

type fakeScanner struct {
	result report.Report
	err    error
	opts   scan.Options
}

func (f *fakeScanner) Run(_ context.Context, opts scan.Options, _ chan<- scan.Event) (report.Report, error) {
	f.opts = opts
	return f.result, f.err
}

type fakeProgram struct {
	err error
}

func (f fakeProgram) Run() (tea.Model, error) {
	return tui.NewModel(scan.New()), f.err
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}

func TestRootCommandRunsTUIAndSubcommands(t *testing.T) {
	now := time.Date(2026, 4, 20, 0, 0, 0, 0, time.UTC)
	scanner := &fakeScanner{result: report.Build("windows", rules.ProfileDev, now, []rules.Finding{
		{Path: "C:/Temp/app.log", SizeBytes: 10, Risk: rules.RiskAttention, Category: rules.CategoryLog},
	})}
	var out bytes.Buffer
	tuiCalled := false
	deps := Deps{
		Scanner: scanner,
		RunTUI: func(tui.Model) error {
			tuiCalled = true
			return nil
		},
		LookPath: func(tool string) (string, error) {
			if tool == "go" {
				return "C:/Go/bin/go.exe", nil
			}
			return "", errors.New("missing")
		},
	}
	if err := NewRootCommand(deps, strings.NewReader(""), &out, &out).ExecuteWithArgs(nil); err != nil {
		t.Fatalf("root run failed: %v", err)
	}
	if !tuiCalled {
		t.Fatal("TUI was not called")
	}
	out.Reset()
	if err := NewRootCommand(deps, nil, &out, &out).ExecuteWithArgs([]string{"scan", "--target", "windows", "--profile", "dev"}); err != nil {
		t.Fatalf("scan failed: %v", err)
	}
	if scanner.opts.Target != "windows" || scanner.opts.Profile != rules.ProfileDev || !strings.Contains(out.String(), "C:/Temp/app.log") {
		t.Fatalf("bad scan output/options: %s %+v", out.String(), scanner.opts)
	}
	out.Reset()
	if err := NewRootCommand(deps, nil, &out, &out).ExecuteWithArgs([]string{"scan", "--json"}); err != nil {
		t.Fatalf("json scan failed: %v", err)
	}
	if !strings.Contains(out.String(), `"findings"`) {
		t.Fatalf("missing JSON output: %s", out.String())
	}
	out.Reset()
	path := filepath.Join(t.TempDir(), "report.json")
	if err := NewRootCommand(deps, nil, &out, &out).ExecuteWithArgs([]string{"scan", "--output", path}); err != nil {
		t.Fatalf("output scan failed: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("report was not written: %v", err)
	}
	out.Reset()
	if err := NewRootCommand(deps, nil, &out, &out).ExecuteWithArgs([]string{"doctor"}); err != nil {
		t.Fatalf("doctor failed: %v", err)
	}
	if !strings.Contains(out.String(), "[ok] go") || !strings.Contains(out.String(), "[warn] wsl.exe") {
		t.Fatalf("bad doctor output: %s", out.String())
	}
	if err := NewRootCommand(deps, nil, failingWriter{}, &out).ExecuteWithArgs([]string{"doctor"}); err == nil {
		t.Fatal("expected doctor write error")
	}
	out.Reset()
	if err := NewRootCommand(deps, nil, &out, &out).ExecuteWithArgs([]string{"config"}); err != nil {
		t.Fatalf("config failed: %v", err)
	}
	if !strings.Contains(out.String(), "defaults only") {
		t.Fatalf("bad config output: %s", out.String())
	}
}

func TestRootCommandErrorsAndDefaults(t *testing.T) {
	var out bytes.Buffer
	scanner := &fakeScanner{err: errors.New("scan failed")}
	cmd := NewRootCommand(Deps{Scanner: scanner, RunTUI: func(tui.Model) error { return errors.New("tui failed") }}, nil, &out, &out)
	if err := cmd.ExecuteWithArgs(nil); err == nil {
		t.Fatal("expected tui error")
	}
	if err := NewRootCommand(Deps{Scanner: scanner, RunTUI: func(tui.Model) error { return nil }}, nil, &out, &out).ExecuteWithArgs([]string{"scan"}); err == nil {
		t.Fatal("expected scan error")
	}
	goodScanner := &fakeScanner{result: report.Build("all", rules.ProfileBroad, time.Unix(1, 0), nil)}
	if err := NewRootCommand(Deps{Scanner: goodScanner, RunTUI: func(tui.Model) error { return nil }}, nil, &out, &out).ExecuteWithArgs([]string{"scan", "--output", filepath.Join(t.TempDir(), "missing", "report.json")}); err == nil {
		t.Fatal("expected output error")
	}
	defaulted := NewRootCommand(Deps{}, nil, &out, &out)
	if defaulted.deps.Scanner == nil || defaulted.deps.RunTUI == nil || defaulted.deps.LookPath == nil {
		t.Fatal("defaults were not applied")
	}
}

func TestMainDoctorLinesAndBubbleTeaRunner(t *testing.T) {
	var out bytes.Buffer
	if code := Main([]string{"--help"}, nil, &out, &out); code != 0 {
		t.Fatalf("help returned %d", code)
	}
	if code := Main([]string{"missing"}, nil, &out, &out); code != 1 {
		t.Fatalf("missing command returned %d", code)
	}
	lines := DoctorLines(func(string) (string, error) { return "ok", nil })
	if len(lines) != 2 || !strings.Contains(lines[0], "[ok]") {
		t.Fatalf("bad doctor lines: %+v", lines)
	}
	oldProgram := newProgram
	defer func() { newProgram = oldProgram }()
	newProgram = func(tui.Model) teaProgram { return fakeProgram{} }
	if err := runBubbleTea(tui.NewModel(scan.New())); err != nil {
		t.Fatalf("runBubbleTea failed: %v", err)
	}
	newProgram = func(tui.Model) teaProgram { return fakeProgram{err: errors.New("tea failed")} }
	if err := runBubbleTea(tui.NewModel(scan.New())); err == nil {
		t.Fatal("expected Bubble Tea error")
	}
	if newBubbleTeaProgram(tui.NewModel(scan.New())) == nil {
		t.Fatal("expected default Bubble Tea program")
	}
}
