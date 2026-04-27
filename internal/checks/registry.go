package checks

import (
	"fmt"
	"sort"
	"strings"

	"github.com/orange-dot/balkan-devops-agent/internal/engine"
)

// Registry groups deterministic checks by logical agent/check pack.
type Registry struct {
	checks []engine.Check
}

// DefaultRegistry returns the initial offline MVP checks.
func DefaultRegistry() Registry {
	return Registry{checks: []engine.Check{
		PrivateKeyBlock(),
		SecretAssignment(),
		CommittedEnvFile(),
		GitHubActionRefPinning(),
		GitHubWorkflowBroadPermissions(),
		DockerLatestTag(),
		DockerRootUser(),
		CommittedLogFile(),
		CommittedBuildOutput(),
	}}
}

// Select filters checks by agent. Empty agent returns all checks.
func (r Registry) Select(agent string) ([]engine.Check, error) {
	agent = strings.ToLower(strings.TrimSpace(agent))
	if agent == "" {
		return append([]engine.Check(nil), r.checks...), nil
	}
	return r.SelectAgents([]string{agent})
}

// SelectAgents filters checks by one or more agents. Empty agents returns all checks.
func (r Registry) SelectAgents(agents []string) ([]engine.Check, error) {
	if len(agents) == 0 {
		return append([]engine.Check(nil), r.checks...), nil
	}

	want := make(map[string]bool)
	for _, agent := range agents {
		agent = strings.ToLower(strings.TrimSpace(agent))
		if agent != "" {
			want[agent] = true
		}
	}
	if len(want) == 0 {
		return append([]engine.Check(nil), r.checks...), nil
	}

	var selected []engine.Check
	for _, check := range r.checks {
		if want[check.Agent()] {
			selected = append(selected, check)
		}
	}
	if len(selected) == 0 {
		return nil, fmt.Errorf("unknown agent selection %v; known agents: %s", agents, strings.Join(r.Agents(), ", "))
	}
	return selected, nil
}

// Agents returns known check packs.
func (r Registry) Agents() []string {
	seen := make(map[string]bool)
	for _, check := range r.checks {
		seen[check.Agent()] = true
	}
	agents := make([]string, 0, len(seen))
	for agent := range seen {
		agents = append(agents, agent)
	}
	sort.Strings(agents)
	return agents
}
