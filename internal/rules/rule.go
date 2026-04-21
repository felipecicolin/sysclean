package rules

import (
	"path/filepath"
	"strings"
	"time"
)

type Context struct {
	Now            time.Time
	Age            time.Duration
	NormalizedPath string
	Ext            string
	LargeFileBytes int64
	OldFileAge     time.Duration
	Profile        Profile
}

type Match struct {
	Category   Category
	Risk       Risk
	Reason     string
	Suggestion string
}

type Rule interface {
	Match(FileInfo, Context) (Match, bool)
}

func defaultRules() []Rule {
	return []Rule{
		CacheRule{},
		TempRule{},
		LogRule{},
		CrashDumpRule{},
		InstallerRule{},
		LargeOldFileRule{},
		LargeFileRule{},
		OldFileRule{},
	}
}

func ignoredSystemFile(path string) bool {
	switch strings.ToLower(filepath.Base(path)) {
	case "desktop.ini", "thumbs.db", ".ds_store":
		return true
	default:
		return false
	}
}

func profileAllows(profile Profile, category Category, path string) bool {
	switch NormalizeProfile(profile) {
	case ProfileDev:
		return category == CategoryCache || category == CategoryTemp || strings.Contains(path, "/go/pkg/mod/") || strings.Contains(path, "/node_modules/")
	case ProfileDownloads:
		return category == CategoryInstaller || strings.Contains(path, "/downloads/")
	default:
		return true
	}
}
