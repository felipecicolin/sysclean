package rules

import "time"

type Risk string

const (
	RiskSafe      Risk = "safe"
	RiskAttention Risk = "attention"
	RiskManual    Risk = "manual"
)

type Category string

const (
	CategoryCache     Category = "cache"
	CategoryTemp      Category = "temp"
	CategoryLog       Category = "log"
	CategoryCrash     Category = "crash"
	CategoryInstaller Category = "installer"
	CategoryLarge     Category = "large"
	CategoryOld       Category = "old"
)

type Profile string

const (
	ProfileBroad     Profile = "broad"
	ProfileDev       Profile = "dev"
	ProfileDownloads Profile = "downloads"
)

type FileInfo struct {
	Path    string
	Size    int64
	ModTime time.Time
	Origin  string
}

type Finding struct {
	Path       string   `json:"path"`
	SizeBytes  int64    `json:"size_bytes"`
	AgeDays    int      `json:"age_days"`
	Category   Category `json:"category"`
	Origin     string   `json:"origin"`
	Risk       Risk     `json:"risk"`
	Reason     string   `json:"reason"`
	Suggestion string   `json:"suggestion"`
}

func NormalizeProfile(profile Profile) Profile {
	switch profile {
	case ProfileDev, ProfileDownloads:
		return profile
	default:
		return ProfileBroad
	}
}
