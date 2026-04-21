package provider

import (
	"context"
	"errors"

	"github.com/felip/sysclean/internal/rules"
)

type Root struct {
	Path   string
	Origin string
	Target string
}

type Provider interface {
	Name() string
	Roots(context.Context, rules.Profile) ([]Root, error)
}

func DefaultProviders() []Provider {
	return []Provider{WindowsProvider{}, WSLProvider{}}
}

func Select(target string, providers []Provider) ([]Provider, error) {
	if target == "" || target == "all" {
		return providers, nil
	}
	for _, candidate := range providers {
		if candidate.Name() == target {
			return []Provider{candidate}, nil
		}
	}
	return nil, errors.New("unknown target: " + target)
}
