package checks

import (
	"context"
	"regexp"
	"strings"

	"github.com/orange-dot/balkan-devops-agent/internal/engine"
)

const ciAgent = "ci"

var fullGitSHARef = regexp.MustCompile(`@[0-9a-fA-F]{40}$`)

// GitHubActionRefPinning flags workflow action references that are not pinned to a full commit SHA.
func GitHubActionRefPinning() engine.Check {
	return engine.CheckFunc{
		RuleID: "ci.github-action-ref-pinning",
		Pack:   ciAgent,
		Fn: func(ctx context.Context, file engine.File) ([]engine.Finding, error) {
			if !isGitHubWorkflow(file.Path) {
				return nil, nil
			}

			var findings []engine.Finding
			for lineNo, line := range lines(file.Content) {
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				default:
				}
				trimmed := strings.TrimSpace(line)
				trimmed = strings.TrimSpace(strings.TrimPrefix(trimmed, "-"))
				if !strings.HasPrefix(trimmed, "uses:") {
					continue
				}
				ref := strings.TrimSpace(strings.TrimPrefix(trimmed, "uses:"))
				ref = strings.Trim(ref, `"'`)
				if ref == "" || strings.HasPrefix(ref, "docker://") || fullGitSHARef.MatchString(ref) {
					continue
				}
				findings = append(findings, engine.Finding{
					RuleID:         "ci.github-action-ref-pinning",
					Agent:          ciAgent,
					Title:          "GitHub Action is not pinned to a full commit SHA",
					Severity:       engine.SeverityMedium,
					Confidence:     "high",
					File:           file.Path,
					Line:           lineNo + 1,
					Evidence:       cleanEvidence(trimmed),
					Recommendation: "Pin third-party and official GitHub Actions to a full commit SHA to reduce supply-chain risk.",
				})
			}
			return findings, nil
		},
	}
}

// GitHubWorkflowBroadPermissions flags broad workflow token write permissions.
func GitHubWorkflowBroadPermissions() engine.Check {
	return engine.CheckFunc{
		RuleID: "ci.github-workflow-broad-permissions",
		Pack:   ciAgent,
		Fn: func(ctx context.Context, file engine.File) ([]engine.Finding, error) {
			if !isGitHubWorkflow(file.Path) {
				return nil, nil
			}

			var findings []engine.Finding
			for lineNo, line := range lines(file.Content) {
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				default:
				}
				trimmed := strings.TrimSpace(line)
				lower := strings.ToLower(trimmed)
				if strings.Contains(lower, "permissions: write-all") {
					findings = append(findings, engine.Finding{
						RuleID:         "ci.github-workflow-broad-permissions",
						Agent:          ciAgent,
						Title:          "Workflow grants write-all token permissions",
						Severity:       engine.SeverityHigh,
						Confidence:     "high",
						File:           file.Path,
						Line:           lineNo + 1,
						Evidence:       cleanEvidence(trimmed),
						Recommendation: "Replace write-all with the minimum explicit permissions required by the workflow.",
					})
				}
			}
			return findings, nil
		},
	}
}
