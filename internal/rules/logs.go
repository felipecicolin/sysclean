package rules

type LogRule struct{}

func (LogRule) Match(_ FileInfo, ctx Context) (Match, bool) {
	if ctx.Ext == ".log" {
		return Match{Category: CategoryLog, Risk: RiskAttention, Reason: "log file", Suggestion: "keep recent logs if you are debugging an issue"}, true
	}
	return Match{}, false
}
