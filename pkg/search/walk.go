package search

import (
	"context"
	"io/fs"
	"path/filepath"
	"strings"
)

func (s *Searcher) walk(ctx context.Context, root string, tasks chan<- task) error {
	return filepath.WalkDir(root, func(osPathname string, de fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if osPathname == root {
			return nil
		}
		if de.IsDir() {
			if s.shouldIgnore(osPathname, de.Name()) {
				return filepath.SkipDir
			}
			return nil
		}

		if s.shouldProcess(osPathname, de.Name()) {
			select {
			case tasks <- task{path: osPathname}:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	})
}

func (s *Searcher) shouldIgnore(path, name string) bool {
	if !s.IncludeHidden && strings.HasPrefix(name, ".") && name != "." {
		return true
	}
	for _, ignore := range s.Ignore {
		if ignore != "" && strings.Contains(path, ignore) {
			return true
		}
	}
	return false
}

func (s *Searcher) shouldProcess(path, name string) bool {
	if s.shouldIgnore(path, name) {
		return false
	}
	if len(s.Extensions) == 0 {
		return true
	}
	ext := strings.ToLower(filepath.Ext(name))
	for _, e := range s.Extensions {
		norm := strings.ToLower(strings.TrimSpace(e))
		if norm == "" {
			continue
		}
		if !strings.HasPrefix(norm, ".") {
			norm = "." + norm
		}
		if ext == norm {
			return true
		}
	}
	return false
}
