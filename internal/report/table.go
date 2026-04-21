package report

import (
	"fmt"
	"strings"
)

func FormatTable(r Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Target: %s  Profile: %s  Findings: %d  Size: %s\n", r.Target, r.Profile, r.Summary.TotalFindings, FormatBytes(r.Summary.TotalBytes))
	fmt.Fprintln(&b, "RISK       CATEGORY     SIZE       AGE   PATH")
	for _, finding := range r.Findings {
		fmt.Fprintf(&b, "%-10s %-12s %-10s %4dd %s\n", finding.Risk, finding.Category, FormatBytes(finding.SizeBytes), finding.AgeDays, finding.Path)
	}
	return strings.TrimRight(b.String(), "\n")
}
