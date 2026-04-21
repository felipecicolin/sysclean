package scan

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/felip/sysclean/internal/provider"
	"github.com/felip/sysclean/internal/report"
	"github.com/felip/sysclean/internal/rules"
)

type fakeProvider struct {
	name  string
	roots []provider.Root
	err   error
}

func (f fakeProvider) Name() string { return f.name }
func (f fakeProvider) Roots(context.Context, rules.Profile) ([]provider.Root, error) {
	return f.roots, f.err
}

type fakeEntry struct {
	name    string
	isDir   bool
	info    fs.FileInfo
	infoErr error
}

func (f fakeEntry) Name() string               { return f.name }
func (f fakeEntry) IsDir() bool                { return f.isDir }
func (f fakeEntry) Type() fs.FileMode          { return 0 }
func (f fakeEntry) Info() (fs.FileInfo, error) { return f.info, f.infoErr }

type fakeFileInfo struct {
	name    string
	size    int64
	modTime time.Time
}

func (f fakeFileInfo) Name() string       { return f.name }
func (f fakeFileInfo) Size() int64        { return f.size }
func (f fakeFileInfo) Mode() fs.FileMode  { return 0 }
func (f fakeFileInfo) ModTime() time.Time { return f.modTime }
func (f fakeFileInfo) IsDir() bool        { return false }
func (f fakeFileInfo) Sys() any           { return nil }

func TestRunScansRoots(t *testing.T) {
	root := t.TempDir()
	cacheDir := filepath.Join(root, "Cache")
	if err := os.Mkdir(cacheDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cacheFile := filepath.Join(cacheDir, "file.bin")
	installer := filepath.Join(root, "Downloads", "setup.msi")
	if err := os.Mkdir(filepath.Dir(installer), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{cacheFile, installer} {
		if err := os.WriteFile(path, []byte("data"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Date(2026, 4, 20, 0, 0, 0, 0, time.UTC)
	events := make(chan Event, 16)
	result, err := New().Run(context.Background(), Options{
		Roots:       []provider.Root{{Path: root, Origin: "tmp", Target: "windows"}},
		Workers:     1,
		Now:         now,
		MaxFindings: 1,
	}, events)
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if result.Target != "all" || result.Summary.TotalFindings != 1 {
		t.Fatalf("unexpected result: %+v", result)
	}
	if len(events) == 0 {
		t.Fatal("expected scan events")
	}
}

func TestRunWithProvidersAndErrors(t *testing.T) {
	_, err := New().Run(context.Background(), Options{Target: "missing", Providers: []provider.Provider{fakeProvider{name: "windows"}}}, nil)
	if err == nil {
		t.Fatal("expected unknown target")
	}
	result, err := New().Run(context.Background(), Options{Providers: []provider.Provider{fakeProvider{name: "windows", err: errors.New("skip")}}}, nil)
	if err != nil {
		t.Fatalf("provider errors should be skipped: %v", err)
	}
	if result.Summary.TotalFindings != 0 {
		t.Fatalf("unexpected findings: %+v", result)
	}
	roots, err := resolveRoots(context.Background(), Options{Providers: []provider.Provider{fakeProvider{name: "windows", roots: []provider.Root{{Path: "x"}}}}, Target: "windows"})
	if err != nil || len(roots) != 1 {
		t.Fatalf("resolveRoots = %+v %v", roots, err)
	}
	if _, err := resolveRoots(context.Background(), Options{Target: "mac"}); err == nil {
		t.Fatal("expected default provider selection error")
	}
}

func TestWalkRootBranches(t *testing.T) {
	oldWalk := pathWalkDir
	defer func() { pathWalkDir = oldWalk }()
	now := time.Date(2026, 4, 20, 0, 0, 0, 0, time.UTC)
	pathWalkDir = func(root string, fn fs.WalkDirFunc) error {
		_ = fn(root, fakeEntry{name: "root", isDir: true}, nil)
		_ = fn(filepath.Join(root, "bad"), nil, errors.New("walk error"))
		_ = fn(filepath.Join(root, "info"), fakeEntry{name: "info", infoErr: errors.New("info error")}, nil)
		_ = fn(filepath.Join(root, "file.log"), fakeEntry{name: "file.log", info: fakeFileInfo{name: "file.log", size: 2, modTime: now}}, nil)
		return errors.New("ignored")
	}
	files := make(chan rules.FileInfo, 1)
	events := make(chan Event, 8)
	walkRoot(context.Background(), provider.Root{Path: "root", Origin: "origin", Target: "windows"}, files, events)
	if got := (<-files).Origin; got != "windows:origin" {
		t.Fatalf("bad origin: %s", got)
	}
	if len(events) < 4 {
		t.Fatalf("expected branch events, got %d", len(events))
	}
}

func TestWalkRootCancellation(t *testing.T) {
	oldWalk := pathWalkDir
	defer func() { pathWalkDir = oldWalk }()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	walkRoot(ctx, provider.Root{Path: "root"}, make(chan rules.FileInfo), make(chan Event))

	ctx, cancel = context.WithCancel(context.Background())
	pathWalkDir = func(root string, fn fs.WalkDirFunc) error {
		cancel()
		if err := fn(filepath.Join(root, "file.log"), fakeEntry{name: "file.log", info: fakeFileInfo{name: "file.log"}}, nil); !errors.Is(err, context.Canceled) {
			t.Fatalf("expected canceled callback, got %v", err)
		}
		return nil
	}
	walkRoot(ctx, provider.Root{Path: "root"}, make(chan rules.FileInfo), nil)

	ctx, cancel = context.WithCancel(context.Background())
	events := make(chan Event)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for event := range events {
			if event.Kind == EventVisited {
				cancel()
			}
		}
	}()
	pathWalkDir = func(root string, fn fs.WalkDirFunc) error {
		return fn(filepath.Join(root, "file.log"), fakeEntry{name: "file.log", info: fakeFileInfo{name: "file.log"}}, nil)
	}
	walkRoot(ctx, provider.Root{Path: "root"}, make(chan rules.FileInfo), events)
	close(events)
	<-done
}

func TestClassifyFilesAndCollect(t *testing.T) {
	now := time.Date(2026, 4, 20, 0, 0, 0, 0, time.UTC)
	classifier := rules.DefaultClassifier(now, rules.ProfileBroad)
	files := make(chan rules.FileInfo, 2)
	findings := make(chan rules.Finding, 1)
	files <- rules.FileInfo{Path: "note.txt", Size: 1, ModTime: now}
	files <- rules.FileInfo{Path: "app.log", Size: 1, ModTime: now}
	close(files)
	classifyFiles(context.Background(), classifier, files, findings)
	close(findings)
	if len(findings) != 1 {
		t.Fatalf("expected one finding, got %d", len(findings))
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	classifyFiles(ctx, classifier, make(chan rules.FileInfo), make(chan rules.Finding))

	ctx, cancel = context.WithCancel(context.Background())
	blockedFiles := make(chan rules.FileInfo)
	blockedDone := make(chan struct{})
	go func() {
		classifyFiles(ctx, classifier, blockedFiles, make(chan rules.Finding))
		close(blockedDone)
	}()
	blockedFiles <- rules.FileInfo{Path: "app.log", Size: 1, ModTime: now}
	cancel()
	<-blockedDone

	findingCh := make(chan rules.Finding, 2)
	findingCh <- rules.Finding{Path: "one"}
	findingCh <- rules.Finding{Path: "two"}
	close(findingCh)
	events := make(chan Event, 2)
	collected := collectFindings(context.Background(), findingCh, events, 1)
	if len(collected) != 1 || len(events) != 1 {
		t.Fatalf("collectFindings = %+v events=%d", collected, len(events))
	}
	empty := make(chan rules.Finding)
	close(empty)
	if got := collectFindings(context.Background(), empty, nil, 0); len(got) != 0 {
		t.Fatalf("expected empty collect, got %+v", got)
	}
	ctx, cancel = context.WithCancel(context.Background())
	cancel()
	if got := collectFindings(ctx, make(chan rules.Finding), nil, 0); len(got) != 0 {
		t.Fatalf("expected canceled collect, got %+v", got)
	}
}

func TestHelpers(t *testing.T) {
	oldCPU := numCPU
	defer func() { numCPU = oldCPU }()
	if workerCount(7) != 7 {
		t.Fatal("configured worker count ignored")
	}
	numCPU = func() int { return 1 }
	if workerCount(0) != 2 {
		t.Fatal("small cpu count should use minimum")
	}
	numCPU = func() int { return 8 }
	if workerCount(0) != 8 {
		t.Fatal("cpu count should be used")
	}
	if targetName("") != "all" || targetName("wsl") != "wsl" {
		t.Fatal("bad target names")
	}
}

var _ = report.Report{}
