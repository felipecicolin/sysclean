package rules

import "strings"

type TempRule struct{}

func (TempRule) Match(_ FileInfo, ctx Context) (Match, bool) {
	if strings.Contains(ctx.NormalizedPath, "/temp/") || strings.Contains(ctx.NormalizedPath, "/tmp/") {
		return Match{Category: CategoryTemp, Risk: RiskSafe, Reason: "temporary directory content", Suggestion: "delete only after closing related applications"}, true
	}
	return Match{}, false
}
