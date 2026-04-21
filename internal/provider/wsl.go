package provider

import (
	"context"
	"errors"
	"path/filepath"
	"strings"

	"github.com/felip/sysclean/internal/rules"
)

type WSLProvider struct {
	FS       FileSystem
	Exec     Executor
	RootBase string
}

func (p WSLProvider) Name() string { return "wsl" }

func (p WSLProvider) Roots(ctx context.Context, profile rules.Profile) ([]Root, error) {
	executor := p.executor()
	if _, err := executor.LookPath("wsl.exe"); err != nil {
		return nil, err
	}
	out, err := executor.Output(ctx, "wsl.exe", "--list", "--quiet")
	if err != nil {
		return nil, err
	}
	distros := ParseWSLDistros(string(out))
	if len(distros) == 0 {
		return nil, errors.New("no WSL distributions found")
	}
	return existingRoots(p.fileSystem(), "wsl", p.candidates(distros, profile)), nil
}

func (p WSLProvider) executor() Executor {
	if p.Exec != nil {
		return p.Exec
	}
	return newCommandExecutor()
}

func (p WSLProvider) fileSystem() FileSystem {
	if p.FS != nil {
		return p.FS
	}
	return OSFileSystem{}
}

func (p WSLProvider) candidates(distros []string, profile rules.Profile) []string {
	rootBase := p.RootBase
	if rootBase == "" {
		rootBase = `\\wsl.localhost`
	}
	candidates := make([]string, 0, len(distros)*3)
	for _, distro := range distros {
		base := filepath.Join(rootBase, distro)
		candidates = append(candidates, filepath.Join(base, "home"))
		if rules.NormalizeProfile(profile) != rules.ProfileDownloads {
			candidates = append(candidates, filepath.Join(base, "tmp"), filepath.Join(base, "var", "cache"))
		}
	}
	return candidates
}

func ParseWSLDistros(raw string) []string {
	clean := strings.ReplaceAll(raw, "\x00", "")
	lines := strings.Split(clean, "\n")
	distros := make([]string, 0, len(lines))
	for _, line := range lines {
		name := strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if name != "" {
			distros = append(distros, name)
		}
	}
	return distros
}
