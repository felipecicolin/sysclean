package provider

import (
	"os"
	"path/filepath"
)

type FileSystem interface {
	UserHomeDir() (string, error)
	Getenv(string) string
	Stat(string) (os.FileInfo, error)
}

type OSFileSystem struct{}

func (OSFileSystem) UserHomeDir() (string, error) { return os.UserHomeDir() }
func (OSFileSystem) Getenv(key string) string     { return os.Getenv(key) }
func (OSFileSystem) Stat(path string) (os.FileInfo, error) {
	return os.Stat(path)
}

func existingRoots(fs FileSystem, target string, candidates []string) []Root {
	seen := map[string]bool{}
	roots := []Root{}
	for _, path := range candidates {
		if path == "" || seen[path] {
			continue
		}
		if info, err := fs.Stat(path); err == nil && info.IsDir() {
			roots = append(roots, Root{Path: path, Origin: filepath.Base(path), Target: target})
			seen[path] = true
		}
	}
	return roots
}
