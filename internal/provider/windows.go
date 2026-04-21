package provider

import (
	"context"
	"path/filepath"

	"github.com/felip/sysclean/internal/rules"
)

type WindowsProvider struct {
	FS FileSystem
}

func (p WindowsProvider) Name() string { return "windows" }

func (p WindowsProvider) Roots(_ context.Context, profile rules.Profile) ([]Root, error) {
	fs := p.FS
	if fs == nil {
		fs = OSFileSystem{}
	}
	home, err := fs.UserHomeDir()
	if err != nil {
		return nil, err
	}
	return existingRoots(fs, "windows", windowsCandidates(fs, home, profile)), nil
}

func windowsCandidates(fs FileSystem, home string, profile rules.Profile) []string {
	localAppData := fs.Getenv("LOCALAPPDATA")
	programData := fs.Getenv("PROGRAMDATA")
	temp := fs.Getenv("TEMP")
	downloads := filepath.Join(home, "Downloads")
	switch rules.NormalizeProfile(profile) {
	case rules.ProfileDownloads:
		return []string{downloads}
	case rules.ProfileDev:
		return []string{filepath.Join(home, ".cache"), filepath.Join(home, "go", "pkg", "mod"), temp, filepath.Join(localAppData, "Temp")}
	default:
		return []string{
			home,
			downloads,
			temp,
			filepath.Join(home, ".cache"),
			filepath.Join(home, "go", "pkg", "mod"),
			filepath.Join(localAppData, "Temp"),
			filepath.Join(localAppData, "CrashDumps"),
			programData,
		}
	}
}
