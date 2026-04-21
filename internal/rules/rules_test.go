package rules

import (
	"testing"
	"time"
)

func TestNormalizeProfile(t *testing.T) {
	if got := NormalizeProfile(ProfileDev); got != ProfileDev {
		t.Fatalf("dev profile changed to %s", got)
	}
	if got := NormalizeProfile(Profile("unknown")); got != ProfileBroad {
		t.Fatalf("unknown profile = %s", got)
	}
}

func TestClassifier(t *testing.T) {
	now := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	old := now.Add(-120 * 24 * time.Hour)
	recent := now.Add(-24 * time.Hour)
	tests := []struct {
		name     string
		profile  Profile
		file     FileInfo
		matched  bool
		category Category
		risk     Risk
	}{
		{"negative size", ProfileBroad, FileInfo{Path: "bad", Size: -1, ModTime: recent}, false, "", ""},
		{"system metadata", ProfileBroad, FileInfo{Path: "C:/Users/me/Downloads/desktop.ini", Size: 1, ModTime: old}, false, "", ""},
		{"cache", ProfileBroad, FileInfo{Path: "C:/Users/me/.cache/pkg/file.bin", Size: 10, ModTime: recent}, true, CategoryCache, RiskSafe},
		{"temp", ProfileBroad, FileInfo{Path: "C:/Temp/app/file.tmp", Size: 10, ModTime: recent}, true, CategoryTemp, RiskSafe},
		{"log", ProfileBroad, FileInfo{Path: "C:/Logs/app.log", Size: 10, ModTime: recent}, true, CategoryLog, RiskAttention},
		{"crash dmp", ProfileBroad, FileInfo{Path: "C:/Crash/app.dmp", Size: 10, ModTime: recent}, true, CategoryCrash, RiskAttention},
		{"crash dump", ProfileBroad, FileInfo{Path: "C:/Crash/app.dump", Size: 10, ModTime: recent}, true, CategoryCrash, RiskAttention},
		{"installer downloads", ProfileBroad, FileInfo{Path: "C:/Users/me/Downloads/setup.exe", Size: 10, ModTime: recent}, true, CategoryInstaller, RiskAttention},
		{"installer old", ProfileBroad, FileInfo{Path: "C:/Archive/setup.deb", Size: 10, ModTime: old}, true, CategoryInstaller, RiskAttention},
		{"large old", ProfileBroad, FileInfo{Path: "C:/Data/video.mov", Size: 300 * 1024 * 1024, ModTime: old}, true, CategoryLarge, RiskManual},
		{"large recent", ProfileBroad, FileInfo{Path: "C:/Data/video.mov", Size: 300 * 1024 * 1024, ModTime: recent}, true, CategoryLarge, RiskManual},
		{"old", ProfileBroad, FileInfo{Path: "C:/Data/note.txt", Size: 10, ModTime: old}, true, CategoryOld, RiskAttention},
		{"none", ProfileBroad, FileInfo{Path: "C:/Data/note.txt", Size: 10, ModTime: recent}, false, "", ""},
		{"dev allows module cache", ProfileDev, FileInfo{Path: "C:/Users/me/go/pkg/mod/example.txt", Size: 10, ModTime: old}, true, CategoryOld, RiskAttention},
		{"dev rejects unrelated log", ProfileDev, FileInfo{Path: "C:/Logs/app.log", Size: 10, ModTime: recent}, false, "", ""},
		{"downloads allows old download", ProfileDownloads, FileInfo{Path: "C:/Users/me/Downloads/readme.txt", Size: 10, ModTime: old}, true, CategoryOld, RiskAttention},
		{"downloads rejects unrelated old", ProfileDownloads, FileInfo{Path: "C:/Archive/readme.txt", Size: 10, ModTime: old}, false, "", ""},
		{"non installer extension", ProfileBroad, FileInfo{Path: "C:/Users/me/Downloads/archive.zip", Size: 10, ModTime: recent}, false, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			classifier := DefaultClassifier(now, tt.profile)
			finding, matched := classifier.Classify(tt.file)
			if matched != tt.matched {
				t.Fatalf("matched = %v, want %v", matched, tt.matched)
			}
			if !matched {
				return
			}
			if finding.Category != tt.category || finding.Risk != tt.risk {
				t.Fatalf("finding = %s/%s, want %s/%s", finding.Category, finding.Risk, tt.category, tt.risk)
			}
			if finding.AgeDays < 0 || finding.Path != tt.file.Path {
				t.Fatalf("unexpected finding metadata: %+v", finding)
			}
		})
	}
}

func TestClassifierUsesCurrentTimeWhenNowIsZero(t *testing.T) {
	classifier := DefaultClassifier(time.Time{}, ProfileBroad)
	finding, matched := classifier.Classify(FileInfo{
		Path:    "C:/Users/me/.cache/pkg/file.bin",
		Size:    1,
		ModTime: time.Now(),
		Origin:  "test",
	})
	if !matched || finding.Origin != "test" {
		t.Fatalf("expected cache finding with origin, got %+v matched=%v", finding, matched)
	}
}

func TestClassifierUsesCustomRules(t *testing.T) {
	now := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	classifier := DefaultClassifier(now, ProfileBroad)
	classifier.Rules = []Rule{customRule{}}
	finding, matched := classifier.Classify(FileInfo{
		Path:    "C:/Data/custom.bin",
		Size:    1,
		ModTime: now,
		Origin:  "custom",
	})
	if !matched || finding.Category != CategoryCache {
		t.Fatalf("expected custom rule match, got %+v matched=%v", finding, matched)
	}
}

func TestClassifierFallsBackToDefaultRules(t *testing.T) {
	now := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	classifier := DefaultClassifier(now, ProfileBroad)
	classifier.Rules = nil
	finding, matched := classifier.Classify(FileInfo{
		Path:    "C:/Logs/app.log",
		Size:    1,
		ModTime: now,
	})
	if !matched || finding.Category != CategoryLog {
		t.Fatalf("expected default rule fallback, got %+v matched=%v", finding, matched)
	}
}

type customRule struct{}

func (customRule) Match(FileInfo, Context) (Match, bool) {
	return Match{Category: CategoryCache, Risk: RiskSafe, Reason: "custom", Suggestion: "custom"}, true
}
