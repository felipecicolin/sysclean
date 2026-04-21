package scan

import (
	"context"
	"io/fs"
	"path/filepath"

	"github.com/felip/sysclean/internal/rules"
)

func walkRoot(ctx context.Context, root providerRoot, files chan<- rules.FileInfo, events chan<- Event) {
	if !sendEvent(ctx, events, Event{Kind: EventRoot, Root: root, Path: root.Path}) {
		return
	}
	_ = pathWalkDir(root.Path, func(path string, entry fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			sendEvent(ctx, events, Event{Kind: EventError, Root: root, Path: path, Err: err})
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			sendEvent(ctx, events, Event{Kind: EventError, Root: root, Path: path, Err: err})
			return nil
		}
		sendEvent(ctx, events, Event{Kind: EventVisited, Root: root, Path: path})
		select {
		case <-ctx.Done():
			return ctx.Err()
		case files <- rules.FileInfo{Path: path, Size: info.Size(), ModTime: info.ModTime(), Origin: root.Target + ":" + root.Origin}:
			return nil
		}
	})
}

var pathWalkDir = filepath.WalkDir
