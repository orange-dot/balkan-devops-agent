package checks

import (
	"context"
	"regexp"
	"strings"

	"github.com/orange-dot/balkan-devops-agent/internal/engine"
)

const securityAgent = "security"

var secretAssignmentPattern = regexp.MustCompile(`(?i)^\s*([a-z0-9_.-]*(api[_-]?key|access[_-]?key|token|secret|password|passwd|private[_-]?key)[a-z0-9_.-]*)\s*[:=]\s*["']?([^"'\s#]+)`)

// PrivateKeyBlock detects committed private key material.
func PrivateKeyBlock() engine.Check {
	return engine.CheckFunc{
		RuleID: "security.private-key-block",
		Pack:   securityAgent,
		Fn: func(ctx context.Context, file engine.File) ([]engine.Finding, error) {
			var findings []engine.Finding
			for lineNo, line := range lines(file.Content) {
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				default:
				}
				upper := strings.ToUpper(line)
				if strings.Contains(upper, "-----BEGIN ") && strings.Contains(upper, "PRIVATE KEY-----") {
					findings = append(findings, engine.Finding{
						RuleID:         "security.private-key-block",
						Agent:          securityAgent,
						Title:          "Committed private key material",
						Severity:       engine.SeverityCritical,
						Confidence:     "high",
						File:           file.Path,
						Line:           lineNo + 1,
						Evidence:       cleanEvidence(line),
						Recommendation: "Remove the private key from the repository, rotate the credential, and store future keys in a secret manager.",
					})
				}
			}
			return findings, nil
		},
	}
}

// SecretAssignment detects likely committed secret values in config-like files.
func SecretAssignment() engine.Check {
	return engine.CheckFunc{
		RuleID: "security.secret-assignment",
		Pack:   securityAgent,
		Fn: func(ctx context.Context, file engine.File) ([]engine.Finding, error) {
			if !isSecretCandidateFile(file.Path) {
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
				if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "//") {
					continue
				}
				match := secretAssignmentPattern.FindStringSubmatch(trimmed)
				if len(match) != 4 || isLikelyPlaceholder(match[3]) {
					continue
				}
				findings = append(findings, engine.Finding{
					RuleID:         "security.secret-assignment",
					Agent:          securityAgent,
					Title:          "Likely committed secret value",
					Severity:       engine.SeverityHigh,
					Confidence:     "medium",
					File:           file.Path,
					Line:           lineNo + 1,
					Evidence:       cleanEvidence(maskSecretEvidence(trimmed, match[3])),
					Recommendation: "Move this value to a secret manager or CI secret store, rotate it if it was real, and commit only a placeholder.",
				})
			}
			return findings, nil
		},
	}
}

// CommittedEnvFile flags committed .env files, while allowing examples.
func CommittedEnvFile() engine.Check {
	return engine.CheckFunc{
		RuleID: "security.committed-env-file",
		Pack:   securityAgent,
		Fn: func(ctx context.Context, file engine.File) ([]engine.Finding, error) {
			name := baseName(file.Path)
			if name != ".env" {
				return nil, nil
			}
			return []engine.Finding{{
				RuleID:         "security.committed-env-file",
				Agent:          securityAgent,
				Title:          "Committed .env file",
				Severity:       engine.SeverityHigh,
				Confidence:     "high",
				File:           file.Path,
				Recommendation: "Remove .env from source control, rotate any values it contained, and commit a safe .env.example instead.",
			}}, nil
		},
	}
}

func isSecretCandidateFile(path string) bool {
	name := strings.ToLower(baseName(path))
	if name == ".env" || strings.HasSuffix(name, ".env") || strings.Contains(name, ".env.") {
		return true
	}
	return hasExt(path, ".env", ".yml", ".yaml", ".json", ".toml", ".ini", ".properties", ".conf", ".cfg")
}

func maskSecretEvidence(line, secret string) string {
	if len(secret) <= 4 {
		return strings.Replace(line, secret, "****", 1)
	}
	visible := secret[:2] + "..." + secret[len(secret)-2:]
	return strings.Replace(line, secret, visible, 1)
}
