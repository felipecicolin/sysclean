package scan

import (
	"time"

	"github.com/felip/sysclean/internal/provider"
	"github.com/felip/sysclean/internal/rules"
)

type EventKind string

const (
	EventRoot    EventKind = "root"
	EventVisited EventKind = "visited"
	EventFinding EventKind = "finding"
	EventError   EventKind = "error"
)

type Event struct {
	Kind    EventKind
	Root    provider.Root
	Path    string
	Finding rules.Finding
	Err     error
}

type Options struct {
	Target      string
	Profile     rules.Profile
	Roots       []provider.Root
	Providers   []provider.Provider
	Workers     int
	Now         time.Time
	MaxFindings int
}

type Scanner struct{}

func New() Scanner {
	return Scanner{}
}
