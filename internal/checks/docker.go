package checks

import (
	"context"
	"regexp"
	"strings"

	"github.com/orange-dot/balkan-devops-agent/internal/engine"
)

const dockerAgent = "docker"

var fromLatestPattern = regexp.MustCompile(`(?i)^FROM\s+\S+:latest(\s|$)`)

// DockerLatestTag flags Docker base images using the mutable latest tag.
func DockerLatestTag() engine.Check {
	return engine.CheckFunc{
		RuleID: "docker.latest-tag",
		Pack:   dockerAgent,
		Fn: func(ctx context.Context, file engine.File) ([]engine.Finding, error) {
			if !isDockerfile(file.Path) {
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
				if fromLatestPattern.MatchString(trimmed) {
					findings = append(findings, engine.Finding{
						RuleID:         "docker.latest-tag",
						Agent:          dockerAgent,
						Title:          "Docker base image uses mutable latest tag",
						Severity:       engine.SeverityMedium,
						Confidence:     "high",
						File:           file.Path,
						Line:           lineNo + 1,
						Evidence:       cleanEvidence(trimmed),
						Recommendation: "Pin the base image to an explicit version or digest to make builds reproducible.",
					})
				}
			}
			return findings, nil
		},
	}
}

// DockerRootUser flags Dockerfiles that leave the final image running as root.
func DockerRootUser() engine.Check {
	return engine.CheckFunc{
		RuleID: "docker.root-user",
		Pack:   dockerAgent,
		Fn: func(ctx context.Context, file engine.File) ([]engine.Finding, error) {
			if !isDockerfile(file.Path) {
				return nil, nil
			}

			var lastUser string
			var lastUserLine int
			var hasRuntimeCommand bool

			for lineNo, line := range lines(file.Content) {
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				default:
				}
				trimmed := strings.TrimSpace(line)
				if trimmed == "" || strings.HasPrefix(trimmed, "#") {
					continue
				}
				upper := strings.ToUpper(trimmed)
				if strings.HasPrefix(upper, "FROM ") {
					lastUser = ""
					lastUserLine = 0
					hasRuntimeCommand = false
					continue
				}
				if strings.HasPrefix(upper, "USER ") {
					lastUser = strings.TrimSpace(trimmed[len("USER "):])
					lastUserLine = lineNo + 1
					continue
				}
				if strings.HasPrefix(upper, "CMD ") || strings.HasPrefix(upper, "ENTRYPOINT ") {
					hasRuntimeCommand = true
				}
			}

			if !hasRuntimeCommand {
				return nil, nil
			}
			if lastUser == "" {
				return []engine.Finding{{
					RuleID:         "docker.root-user",
					Agent:          dockerAgent,
					Title:          "Docker final stage has no non-root USER",
					Severity:       engine.SeverityMedium,
					Confidence:     "medium",
					File:           file.Path,
					Recommendation: "Create an unprivileged user and set USER before the final CMD or ENTRYPOINT.",
				}}, nil
			}
			if strings.EqualFold(lastUser, "root") || lastUser == "0" {
				return []engine.Finding{{
					RuleID:         "docker.root-user",
					Agent:          dockerAgent,
					Title:          "Docker final stage explicitly runs as root",
					Severity:       engine.SeverityHigh,
					Confidence:     "high",
					File:           file.Path,
					Line:           lastUserLine,
					Evidence:       "USER " + lastUser,
					Recommendation: "Run the final container as a dedicated unprivileged user unless root is explicitly required.",
				}}, nil
			}
			return nil, nil
		},
	}
}
