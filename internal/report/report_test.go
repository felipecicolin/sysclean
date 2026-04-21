package report

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/felip/sysclean/internal/rules"
)

func TestBuildSortsAndSummarizes(t *testing.T) {
	now := time.Date(2026, 4, 20, 0, 0, 0, 0, time.UTC)
	r := Build("all", rules.Profile("bad"), now, []rules.Finding{
		{Path: "safe", SizeBytes: 1, Risk: rules.RiskSafe, Category: rules.CategoryCache},
		{Path: "manual", SizeBytes: 2, Risk: rules.RiskManual, Category: rules.CategoryLarge},
		{Path: "manual-bigger", SizeBytes: 4, Risk: rules.RiskManual, Category: rules.CategoryLarge},
		{Path: "unknown", SizeBytes: 10, Risk: rules.Risk("unknown"), Category: rules.CategoryOld},
		{Path: "attention", SizeBytes: 3, Risk: rules.RiskAttention, Category: rules.CategoryLog},
	})
	if r.Profile != rules.ProfileBroad || r.GeneratedAt != now {
		t.Fatalf("unexpected report metadata: %+v", r)
	}
	if got := r.Findings[0].Path; got != "manual-bigger" {
		t.Fatalf("first finding = %s", got)
	}
	if r.Summary.TotalFindings != 5 || r.Summary.TotalBytes != 20 {
		t.Fatalf("bad summary: %+v", r.Summary)
	}
	if r.Summary.ByRisk[rules.RiskManual] != 2 || r.Summary.ByCategory[rules.CategoryLog] != 1 {
		t.Fatalf("missing summary buckets: %+v", r.Summary)
	}
}

func TestWriteJSONAndFile(t *testing.T) {
	r := Build("windows", rules.ProfileBroad, time.Unix(1, 0), nil)
	var buf bytes.Buffer
	if err := WriteJSON(&buf, r); err != nil {
		t.Fatalf("WriteJSON failed: %v", err)
	}
	var decoded Report
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	path := filepath.Join(t.TempDir(), "report.json")
	if err := WriteJSONFile(path, r); err != nil {
		t.Fatalf("WriteJSONFile failed: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("report file missing: %v", err)
	}
	if err := WriteJSONFile(filepath.Join(t.TempDir(), "missing", "report.json"), r); err == nil {
		t.Fatal("expected create error")
	}
}

func TestFormatTableAndBytes(t *testing.T) {
	r := Build("windows", rules.ProfileBroad, time.Unix(1, 0), []rules.Finding{
		{Path: "C:/Temp/file.log", SizeBytes: 2048, AgeDays: 2, Risk: rules.RiskAttention, Category: rules.CategoryLog},
	})
	table := FormatTable(r)
	if !strings.Contains(table, "Target: windows") || !strings.Contains(table, "C:/Temp/file.log") {
		t.Fatalf("unexpected table: %s", table)
	}
	tests := map[int64]string{
		1:           "1 B",
		1024:        "1.0 KB",
		1024 * 1024: "1.0 MB",
		1 << 30:     "1.0 GB",
		1 << 40:     "1.0 TB",
		1 << 60:     "1024.0 PB",
	}
	for size, want := range tests {
		if got := FormatBytes(size); got != want {
			t.Fatalf("FormatBytes(%d) = %s, want %s", size, got, want)
		}
	}
}
