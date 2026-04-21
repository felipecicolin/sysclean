package scan

import (
	"context"

	"github.com/felip/sysclean/internal/provider"
)

type providerRoot = provider.Root

func resolveRoots(ctx context.Context, opts Options) ([]providerRoot, error) {
	if len(opts.Roots) > 0 {
		return opts.Roots, nil
	}
	providers := opts.Providers
	if len(providers) == 0 {
		providers = provider.DefaultProviders()
	}
	selected, err := provider.Select(opts.Target, providers)
	if err != nil {
		return nil, err
	}
	roots := []providerRoot{}
	for _, source := range selected {
		sourceRoots, err := source.Roots(ctx, opts.Profile)
		if err != nil {
			continue
		}
		roots = append(roots, sourceRoots...)
	}
	return roots, nil
}
