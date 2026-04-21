package rules

type OldFileRule struct{}

func (OldFileRule) Match(_ FileInfo, ctx Context) (Match, bool) {
	if ctx.Age >= ctx.OldFileAge {
		return Match{Category: CategoryOld, Risk: RiskAttention, Reason: "old file", Suggestion: "archive or delete only after review"}, true
	}
	return Match{}, false
}
