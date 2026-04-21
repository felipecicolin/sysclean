package provider

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/felip/sysclean/internal/rules"
)

type fakeFS struct {
	home    string
	homeErr error
	env     map[string]string
	paths   map[string]fakeInfo
}

func (f fakeFS) UserHomeDir() (string, error) {
	if f.homeErr != nil {
		return "", f.homeErr
	}
	return f.home, nil
}

func (f fakeFS) Getenv(key string) string {
	return f.env[key]
}

func (f fakeFS) Stat(path string) (os.FileInfo, error) {
	info, ok := f.paths[path]
	if !ok {
		return nil, os.ErrNotExist
	}
	return info, nil
}

type fakeInfo struct {
	name  string
	isDir bool
}

func (f fakeInfo) Name() string       { return f.name }
func (f fakeInfo) Size() int64        { return 0 }
func (f fakeInfo) Mode() os.FileMode  { return 0 }
func (f fakeInfo) ModTime() time.Time { return time.Unix(0, 0) }
func (f fakeInfo) IsDir() bool        { return f.isDir }
func (f fakeInfo) Sys() any           { return nil }

type fakeExec struct {
	pathErr error
	out     string
	outErr  error
}

func (f fakeExec) Output(context.Context, string, ...string) ([]byte, error) {
	return []byte(f.out), f.outErr
}

func (f fakeExec) LookPath(string) (string, error) {
	if f.pathErr != nil {
		return "", f.pathErr
	}
	return "wsl.exe", nil
}

func TestOSFileSystemAndCommandExecutor(t *testing.T) {
	fs := OSFileSystem{}
	if _, err := fs.UserHomeDir(); err != nil {
		t.Fatalf("UserHomeDir failed: %v", err)
	}
	if fs.Getenv("PATH") == "" {
		t.Fatal("expected PATH")
	}
	if info, err := fs.Stat(t.TempDir()); err != nil || !info.IsDir() {
		t.Fatalf("Stat temp dir = %v %v", info, err)
	}
	executor := CommandExecutor{}
	if _, err := executor.LookPath("cmd"); err != nil {
		t.Fatalf("LookPath cmd failed: %v", err)
	}
	if defaultCommandExecutor() == nil {
		t.Fatal("expected default command executor")
	}
	if _, err := executor.Output(context.Background(), "cmd", "/c", "echo", "ok"); err == nil {
		t.Fatal("expected unsupported command error")
	}
	oldCommandOutput := commandOutput
	defer func() { commandOutput = oldCommandOutput }()
	commandOutput = func(_ context.Context, name string, args ...string) ([]byte, error) {
		if name != "wsl.exe" || len(args) != 1 || args[0] != "--help" {
			t.Fatalf("unexpected command: %s %+v", name, args)
		}
		return []byte("ok"), nil
	}
	out, err := executor.Output(context.Background(), "wsl.exe", "--help")
	if err != nil || string(out) != "ok" {
		t.Fatalf("Output wsl = %q %v", out, err)
	}
	cmdOut, err := defaultCommandOutput(context.Background(), "cmd", "/c", "echo", "ok")
	if err != nil || !strings.Contains(string(cmdOut), "ok") {
		t.Fatalf("default command output = %q %v", cmdOut, err)
	}
}

func TestWindowsProviderRoots(t *testing.T) {
	fs := fakeFS{
		home: `C:\Users\me`,
		env: map[string]string{
			"LOCALAPPDATA": `C:\Users\me\AppData\Local`,
			"PROGRAMDATA":  `C:\ProgramData`,
			"TEMP":         `C:\Temp`,
		},
		paths: map[string]fakeInfo{
			`C:\Users\me`:                          {isDir: true},
			`C:\Users\me\Downloads`:                {isDir: true},
			`C:\Temp`:                              {isDir: true},
			`C:\Users\me\.cache`:                   {isDir: true},
			`C:\Users\me\go\pkg\mod`:               {isDir: true},
			`C:\Users\me\AppData\Local\Temp`:       {isDir: true},
			`C:\Users\me\AppData\Local\CrashDumps`: {isDir: true},
			`C:\ProgramData`:                       {isDir: false},
		},
	}
	provider := WindowsProvider{FS: fs}
	if provider.Name() != "windows" {
		t.Fatal("bad provider name")
	}
	roots, err := provider.Roots(context.Background(), rules.ProfileBroad)
	if err != nil {
		t.Fatalf("Roots failed: %v", err)
	}
	if len(roots) != 7 {
		t.Fatalf("roots = %d: %+v", len(roots), roots)
	}
	devRoots, err := provider.Roots(context.Background(), rules.ProfileDev)
	if err != nil {
		t.Fatalf("dev Roots failed: %v", err)
	}
	if len(devRoots) != 4 {
		t.Fatalf("dev roots = %d: %+v", len(devRoots), devRoots)
	}
	downloadRoots, err := provider.Roots(context.Background(), rules.ProfileDownloads)
	if err != nil {
		t.Fatalf("download Roots failed: %v", err)
	}
	if len(downloadRoots) != 1 {
		t.Fatalf("download roots = %d: %+v", len(downloadRoots), downloadRoots)
	}
	_, err = (WindowsProvider{FS: fakeFS{homeErr: errors.New("no home")}}).Roots(context.Background(), rules.ProfileBroad)
	if err == nil {
		t.Fatal("expected home error")
	}
	if _, err := (WindowsProvider{}).Roots(context.Background(), rules.ProfileDownloads); err != nil {
		t.Fatalf("default filesystem roots failed: %v", err)
	}
}

func TestWSLProviderRoots(t *testing.T) {
	fs := fakeFS{paths: map[string]fakeInfo{
		`\\wsl.localhost\Ubuntu\home`:      {isDir: true},
		`\\wsl.localhost\Ubuntu\tmp`:       {isDir: true},
		`\\wsl.localhost\Ubuntu\var\cache`: {isDir: true},
	}}
	provider := WSLProvider{FS: fs, Exec: fakeExec{out: "U\x00b\x00u\x00n\x00t\x00u\x00\r\x00\n\x00"}}
	if provider.Name() != "wsl" {
		t.Fatal("bad provider name")
	}
	roots, err := provider.Roots(context.Background(), rules.ProfileBroad)
	if err != nil {
		t.Fatalf("Roots failed: %v", err)
	}
	if len(roots) != 3 {
		t.Fatalf("roots = %d: %+v", len(roots), roots)
	}
	downloadRoots, err := provider.Roots(context.Background(), rules.ProfileDownloads)
	if err != nil {
		t.Fatalf("download Roots failed: %v", err)
	}
	if len(downloadRoots) != 1 {
		t.Fatalf("download roots = %d: %+v", len(downloadRoots), downloadRoots)
	}
	for _, tc := range []WSLProvider{
		{Exec: fakeExec{pathErr: errors.New("missing")}},
		{Exec: fakeExec{outErr: errors.New("boom")}},
		{Exec: fakeExec{out: "\r\n"}},
	} {
		if _, err := tc.Roots(context.Background(), rules.ProfileBroad); err == nil {
			t.Fatalf("expected error for %+v", tc)
		}
	}
	oldExecutor := newCommandExecutor
	defer func() { newCommandExecutor = oldExecutor }()
	rootBase := t.TempDir()
	if err := os.MkdirAll(rootBase+`/Ubuntu/home`, 0o755); err != nil {
		t.Fatal(err)
	}
	newCommandExecutor = func() Executor { return fakeExec{out: "Ubuntu\n"} }
	defaulted, err := (WSLProvider{RootBase: rootBase}).Roots(context.Background(), rules.ProfileDownloads)
	if err != nil || len(defaulted) != 1 {
		t.Fatalf("default executor/fs roots = %+v %v", defaulted, err)
	}
}

func TestSelectionAndParsing(t *testing.T) {
	if len(DefaultProviders()) != 2 {
		t.Fatal("expected windows and wsl providers")
	}
	providers := []Provider{WindowsProvider{}, WSLProvider{}}
	if selected, err := Select("", providers); err != nil || len(selected) != 2 {
		t.Fatalf("all selection failed: %+v %v", selected, err)
	}
	if selected, err := Select("wsl", providers); err != nil || selected[0].Name() != "wsl" {
		t.Fatalf("wsl selection failed: %+v %v", selected, err)
	}
	if _, err := Select("mac", providers); err == nil {
		t.Fatal("expected unknown target error")
	}
	distros := ParseWSLDistros("Ubuntu\r\n\nDebian\n")
	if strings.Join(distros, ",") != "Ubuntu,Debian" {
		t.Fatalf("bad distros: %+v", distros)
	}
	fs := fakeFS{paths: map[string]fakeInfo{
		"dir":  {isDir: true},
		"file": {isDir: false},
	}}
	roots := existingRoots(fs, "test", []string{"", "missing", "file", "dir", "dir"})
	if len(roots) != 1 || roots[0].Path != "dir" {
		t.Fatalf("existingRoots did not filter candidates: %+v", roots)
	}
}
