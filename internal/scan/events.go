package scan

import (
	"context"

	"github.com/felip/sysclean/internal/rules"
)

func collectFindings(ctx context.Context, findings <-chan rules.Finding, events chan<- Event, limit int) []rules.Finding {
	collected := []rules.Finding{}
	for {
		select {
		case <-ctx.Done():
			return collected
		case finding, ok := <-findings:
			if !ok {
				return collected
			}
			if limit <= 0 || len(collected) < limit {
				collected = append(collected, finding)
				sendEvent(ctx, events, Event{Kind: EventFinding, Finding: finding, Path: finding.Path})
			}
		}
	}
}

func sendEvent(ctx context.Context, events chan<- Event, event Event) bool {
	if events == nil {
		return true
	}
	select {
	case <-ctx.Done():
		return false
	case events <- event:
		return true
	}
}
