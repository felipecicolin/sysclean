package rules

type LargeOldFileRule struct{}

func (LargeOldFileRule) Match(file FileInfo, ctx Context) (Match, bool) {
	if file.Size >= ctx.LargeFileBytes && ctx.Age >= ctx.OldFileAge {
		return Match{Category: CategoryLarge, Risk: RiskManual, Reason: "large and old file", Suggestion: "inspect manually before deleting"}, true
	}
	return Match{}, false
}

type LargeFileRule struct{}

func (LargeFileRule) Match(file FileInfo, ctx Context) (Match, bool) {
	if file.Size >= ctx.LargeFileBytes {
		return Match{Category: CategoryLarge, Risk: RiskManual, Reason: "large file", Suggestion: "inspect manually before deleting"}, true
	}
	return Match{}, false
}
