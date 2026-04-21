package scan

import (
	"context"
	"runtime"
	"sync"

	"github.com/felip/sysclean/internal/rules"
)

func startWorkers(ctx context.Context, workers int, classifier rules.Classifier, files <-chan rules.FileInfo, findings chan<- rules.Finding) {
	var workerWG sync.WaitGroup
	for i := 0; i < workers; i++ {
		workerWG.Add(1)
		go func() {
			defer workerWG.Done()
			classifyFiles(ctx, classifier, files, findings)
		}()
	}
	go func() {
		workerWG.Wait()
		close(findings)
	}()
}

func classifyFiles(ctx context.Context, classifier rules.Classifier, files <-chan rules.FileInfo, findings chan<- rules.Finding) {
	for {
		select {
		case <-ctx.Done():
			return
		case file, ok := <-files:
			if !ok {
				return
			}
			if finding, matched := classifier.Classify(file); matched {
				select {
				case <-ctx.Done():
					return
				case findings <- finding:
				}
			}
		}
	}
}

func workerCount(configured int) int {
	if configured > 0 {
		return configured
	}
	count := numCPU()
	if count < 2 {
		return 2
	}
	return count
}

var numCPU = runtime.NumCPU
