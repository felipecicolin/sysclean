package rules

import "strings"

type InstallerRule struct{}

func (InstallerRule) Match(_ FileInfo, ctx Context) (Match, bool) {
	if isInstaller(ctx.Ext) && (strings.Contains(ctx.NormalizedPath, "/downloads/") || ctx.Age >= ctx.OldFileAge) {
		return Match{Category: CategoryInstaller, Risk: RiskAttention, Reason: "old installer package", Suggestion: "remove after confirming the app is installed or no longer needed"}, true
	}
	return Match{}, false
}

func isInstaller(ext string) bool {
	switch ext {
	case ".msi", ".exe", ".dmg", ".pkg", ".deb", ".rpm":
		return true
	default:
		return false
	}
}
