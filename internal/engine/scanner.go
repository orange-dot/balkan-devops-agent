package engine

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ScanSummary describes the files considered by the scanner.
type ScanSummary struct {
	Files      int   `json:"files"`
	Skipped    int   `json:"skipped"`
	BytesRead  int64 `json:"bytes_read"`
	BytesTotal int64 `json:"bytes_total"`
}

// Scanner walks a repository and loads text-like files for checks.
type Scanner struct {
	MaxFileBytes int64
}

// Scan returns repository-relative files in deterministic order.
func (s Scanner) Scan(ctx context.Context, root string) ([]File, ScanSummary, error) {
	if s.MaxFileBytes <= 0 {
		s.MaxFileBytes = 1024 * 1024
	}

	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, ScanSummary{}, fmt.Errorf("resolving scan path: %w", err)
	}

	var files []File
	var summary ScanSummary

	err = filepath.WalkDir(absRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}

		name := entry.Name()
		if entry.IsDir() {
			if shouldSkipDir(name) {
				return filepath.SkipDir
			}
			return nil
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}

		rel, err := filepath.Rel(absRoot, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)

		summary.Files++
		summary.BytesTotal += info.Size()

		file := File{Path: rel, Size: info.Size()}
		if info.Size() > s.MaxFileBytes {
			file.Skipped = true
			file.Reason = "file exceeds max-bytes"
			summary.Skipped++
			files = append(files, file)
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if isLikelyBinary(data) {
			file.Skipped = true
			file.Reason = "binary file"
			summary.Skipped++
			files = append(files, file)
			return nil
		}

		file.Content = data
		summary.BytesRead += int64(len(data))
		files = append(files, file)
		return nil
	})
	if err != nil {
		return nil, ScanSummary{}, fmt.Errorf("scanning %s: %w", root, err)
	}

	return files, summary, nil
}

func shouldSkipDir(name string) bool {
	switch name {
	case ".git", "node_modules", ".vscode-test", ".next", "dist", "vendor":
		return true
	default:
		return strings.HasPrefix(name, ".cache")
	}
}

func isLikelyBinary(data []byte) bool {
	limit := len(data)
	if limit > 8000 {
		limit = 8000
	}
	for i := 0; i < limit; i++ {
		if data[i] == 0 {
			return true
		}
	}
	return false
}
