package rules

import "strings"

type CacheRule struct{}

func (CacheRule) Match(_ FileInfo, ctx Context) (Match, bool) {
	if strings.Contains(ctx.NormalizedPath, "/cache/") || strings.Contains(ctx.NormalizedPath, "/.cache/") {
		return Match{Category: CategoryCache, Risk: RiskSafe, Reason: "cache directory content", Suggestion: "review the owning app cache before deleting"}, true
	}
	return Match{}, false
}
