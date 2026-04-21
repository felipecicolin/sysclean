package scan

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/felip/sysclean/internal/provider"
	"github.com/felip/sysclean/internal/rules"
)

func BenchmarkScannerRun(b *testing.B) {
	root := b.TempDir()
	now := time.Date(2026, 4, 20, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 200; i++ {
		dir := filepath.Join(root, "cache", fmt.Sprintf("app-%03d", i))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			b.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "data.log"), []byte("diagnostic data"), 0o644); err != nil {
			b.Fatal(err)
		}
	}
	opts := Options{
		Roots:   []provider.Root{{Path: root, Origin: "bench", Target: "windows"}},
		Profile: rules.ProfileBroad,
		Workers: 4,
		Now:     now,
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := New().Run(context.Background(), opts, nil); err != nil {
			b.Fatal(err)
		}
	}
}
