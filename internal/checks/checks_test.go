package checks_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/orange-dot/balkan-devops-agent/internal/checks"
	"github.com/orange-dot/balkan-devops-agent/internal/engine"
)

func TestDefaultRegistryFindsFixtureIssues(t *testing.T) {
	result := runFixtureAudit(t, "")

	wantRules := map[string]int{
		"security.secret-assignment":           1,
		"security.committed-env-file":          1,
		"ci.github-action-ref-pinning":         1,
		"ci.github-workflow-broad-permissions": 1,
		"docker.latest-tag":                    1,
		"docker.root-user":                     1,
		"cleanup.committed-log-file":           1,
		"cleanup.committed-build-output":       1,
	}

	gotRules := make(map[string]int)
	for _, finding := range result.Findings {
		gotRules[finding.RuleID]++
		if finding.Fingerprint == "" {
			t.Fatalf("finding %s has empty fingerprint", finding.RuleID)
		}
	}

	for rule, want := range wantRules {
		if got := gotRules[rule]; got != want {
			t.Fatalf("rule %s count = %d, want %d; all counts: %#v", rule, got, want, gotRules)
		}
	}
	if len(result.Findings) != len(wantRules) {
		t.Fatalf("findings = %d, want %d", len(result.Findings), len(wantRules))
	}
	if !result.Blocks(engine.SeverityHigh) {
		t.Fatal("expected high threshold to block")
	}
	if result.Blocks(engine.SeverityCritical) {
		t.Fatal("did not expect critical threshold to block")
	}
}

func TestRegistrySelectsAgent(t *testing.T) {
	result := runFixtureAudit(t, "docker")

	if len(result.Findings) != 2 {
		t.Fatalf("docker findings = %d, want 2", len(result.Findings))
	}
	for _, finding := range result.Findings {
		if finding.Agent != "docker" {
			t.Fatalf("finding agent = %q, want docker", finding.Agent)
		}
	}
}

func runFixtureAudit(t *testing.T, agent string) *engine.Result {
	t.Helper()

	registry := checks.DefaultRegistry()
	selected, err := registry.Select(agent)
	if err != nil {
		t.Fatalf("Select() error = %v", err)
	}

	runner := engine.Runner{
		Scanner: engine.Scanner{MaxFileBytes: 1024 * 1024},
		Checks:  selected,
	}
	result, err := runner.Run(context.Background(), filepath.Join("testdata", "repo"))
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	return result
}
