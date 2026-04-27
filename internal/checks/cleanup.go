package checks

import (
	"context"
	"path/filepath"
	"strings"

	"github.com/orange-dot/balkan-devops-agent/internal/engine"
)

const cleanupAgent = "cleanup"

// CommittedLogFile flags log files committed into the source tree.
func CommittedLogFile() engine.Check {
	return engine.CheckFunc{
		RuleID: "cleanup.committed-log-file",
		Pack:   cleanupAgent,
		Fn: func(ctx context.Context, file engine.File) ([]engine.Finding, error) {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			default:
			}
			if !strings.HasSuffix(strings.ToLower(file.Path), ".log") {
				return nil, nil
			}
			return []engine.Finding{{
				RuleID:         "cleanup.committed-log-file",
				Agent:          cleanupAgent,
				Title:          "Log file is committed",
				Severity:       engine.SeverityLow,
				Confidence:     "high",
				File:           file.Path,
				Recommendation: "Remove committed logs or move stable examples under explicit fixtures.",
			}}, nil
		},
	}
}

// CommittedBuildOutput flags common generated output directories.
func CommittedBuildOutput() engine.Check {
	return engine.CheckFunc{
		RuleID: "cleanup.committed-build-output",
		Pack:   cleanupAgent,
		Fn: func(ctx context.Context, file engine.File) ([]engine.Finding, error) {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			default:
			}
			path := filepath.ToSlash(file.Path)
			if !isBuildOutputPath(path) {
				return nil, nil
			}
			return []engine.Finding{{
				RuleID:         "cleanup.committed-build-output",
				Agent:          cleanupAgent,
				Title:          "Generated build output appears to be committed",
				Severity:       engine.SeverityLow,
				Confidence:     "medium",
				File:           file.Path,
				Recommendation: "Confirm this generated output is intentionally tracked; otherwise remove it and add the directory to ignore rules.",
			}}, nil
		},
	}
}

func isBuildOutputPath(path string) bool {
	prefixes := []string{
		"out/",
		"build/",
		"coverage/",
		"tmp/",
		"temp/",
	}
	for _, prefix := range prefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}
