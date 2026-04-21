package scan

import (
	"context"
	"sync"
	"time"

	"github.com/felip/sysclean/internal/report"
	"github.com/felip/sysclean/internal/rules"
)

func (Scanner) Run(ctx context.Context, opts Options, events chan<- Event) (report.Report, error) {
	now := scanTime(opts.Now)
	opts.Profile = rules.NormalizeProfile(opts.Profile)
	roots, err := resolveRoots(ctx, opts)
	if err != nil {
		return report.Report{}, err
	}
	files := make(chan rules.FileInfo)
	findings := make(chan rules.Finding)
	classifier := rules.DefaultClassifier(now, opts.Profile)
	startWalkers(ctx, roots, files, events)
	startWorkers(ctx, workerCount(opts.Workers), classifier, files, findings)
	collected := collectFindings(ctx, findings, events, opts.MaxFindings)
	return report.Build(targetName(opts.Target), opts.Profile, now, collected), ctx.Err()
}

func scanTime(configured time.Time) time.Time {
	if configured.IsZero() {
		return time.Now()
	}
	return configured
}

func startWalkers(ctx context.Context, roots []providerRoot, files chan<- rules.FileInfo, events chan<- Event) {
	var walkWG sync.WaitGroup
	for _, root := range roots {
		walkWG.Add(1)
		go func(root providerRoot) {
			defer walkWG.Done()
			walkRoot(ctx, root, files, events)
		}(root)
	}
	go func() {
		walkWG.Wait()
		close(files)
	}()
}

func targetName(target string) string {
	if target == "" {
		return "all"
	}
	return target
}
