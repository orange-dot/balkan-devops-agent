package engine

import (
	"context"
	"fmt"
	"time"
)

// Runner executes deterministic checks against scanned files.
type Runner struct {
	Scanner Scanner
	Checks  []Check
}

// Run scans root and executes all configured checks.
func (r Runner) Run(ctx context.Context, root string) (*Result, error) {
	if len(r.Checks) == 0 {
		return nil, fmt.Errorf("no checks selected")
	}

	start := time.Now()
	files, scanSummary, err := r.Scanner.Scan(ctx, root)
	if err != nil {
		return nil, err
	}

	result := &Result{
		RunID:     NewRunID(start, root),
		Path:      root,
		StartedAt: start,
		Scanned:   scanSummary,
		Metadata: map[string]string{
			"engine": "balkan-devops-agent",
		},
	}

	for _, file := range files {
		if file.Skipped {
			continue
		}
		for _, check := range r.Checks {
			findings, err := check.Run(ctx, file)
			if err != nil {
				return nil, fmt.Errorf("%s on %s: %w", check.ID(), file.Path, err)
			}
			for _, finding := range findings {
				if finding.RuleID == "" {
					finding.RuleID = check.ID()
				}
				if finding.Agent == "" {
					finding.Agent = check.Agent()
				}
				result.Findings = append(result.Findings, finding)
			}
		}
	}

	result.DurationMS = time.Since(start).Milliseconds()
	result.Finalize()
	return result, nil
}
