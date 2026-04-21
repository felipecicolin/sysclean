package report

import (
	"sort"
	"time"

	"github.com/felip/sysclean/internal/rules"
)

type Summary struct {
	TotalFindings int                    `json:"total_findings"`
	TotalBytes    int64                  `json:"total_bytes"`
	ByRisk        map[rules.Risk]int     `json:"by_risk"`
	ByCategory    map[rules.Category]int `json:"by_category"`
}

type Report struct {
	GeneratedAt time.Time       `json:"generated_at"`
	Target      string          `json:"target"`
	Profile     rules.Profile   `json:"profile"`
	Summary     Summary         `json:"summary"`
	Findings    []rules.Finding `json:"findings"`
}

func Build(target string, profile rules.Profile, generatedAt time.Time, findings []rules.Finding) Report {
	sorted := sortedFindings(findings)
	return Report{
		GeneratedAt: generatedAt,
		Target:      target,
		Profile:     rules.NormalizeProfile(profile),
		Summary:     summarize(sorted),
		Findings:    sorted,
	}
}

func sortedFindings(findings []rules.Finding) []rules.Finding {
	sorted := append([]rules.Finding(nil), findings...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Risk != sorted[j].Risk {
			return riskRank(sorted[i].Risk) > riskRank(sorted[j].Risk)
		}
		return sorted[i].SizeBytes > sorted[j].SizeBytes
	})
	return sorted
}

func summarize(findings []rules.Finding) Summary {
	summary := Summary{
		TotalFindings: len(findings),
		ByRisk:        map[rules.Risk]int{},
		ByCategory:    map[rules.Category]int{},
	}
	for _, finding := range findings {
		summary.TotalBytes += finding.SizeBytes
		summary.ByRisk[finding.Risk]++
		summary.ByCategory[finding.Category]++
	}
	return summary
}

func riskRank(risk rules.Risk) int {
	switch risk {
	case rules.RiskManual:
		return 3
	case rules.RiskAttention:
		return 2
	case rules.RiskSafe:
		return 1
	default:
		return 0
	}
}
