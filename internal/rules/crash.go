package rules

type CrashDumpRule struct{}

func (CrashDumpRule) Match(_ FileInfo, ctx Context) (Match, bool) {
	if ctx.Ext == ".dmp" || ctx.Ext == ".dump" {
		return Match{Category: CategoryCrash, Risk: RiskAttention, Reason: "crash dump", Suggestion: "keep only if you need crash diagnostics"}, true
	}
	return Match{}, false
}
