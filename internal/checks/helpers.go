package checks

import (
	"path/filepath"
	"strings"
)

func lines(content []byte) []string {
	text := strings.ReplaceAll(string(content), "\r\n", "\n")
	return strings.Split(text, "\n")
}

func cleanEvidence(value string) string {
	value = strings.TrimSpace(value)
	if len(value) > 160 {
		return value[:157] + "..."
	}
	return value
}

func baseName(path string) string {
	return filepath.Base(filepath.ToSlash(path))
}

func hasExt(path string, exts ...string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	for _, candidate := range exts {
		if ext == candidate {
			return true
		}
	}
	return false
}

func isGitHubWorkflow(path string) bool {
	path = filepath.ToSlash(path)
	return strings.HasPrefix(path, ".github/workflows/") && hasExt(path, ".yml", ".yaml")
}

func isDockerfile(path string) bool {
	name := strings.ToLower(baseName(path))
	return name == "dockerfile" || strings.HasPrefix(name, "dockerfile.")
}

func isLikelyPlaceholder(value string) bool {
	value = strings.ToLower(strings.Trim(value, `"' `))
	if value == "" {
		return true
	}
	placeholders := []string{
		"example",
		"changeme",
		"change_me",
		"placeholder",
		"redacted",
		"xxxxx",
		"your_",
		"your-",
		"${",
		"secret",
		"password",
		"token",
	}
	for _, placeholder := range placeholders {
		if strings.Contains(value, placeholder) {
			return true
		}
	}
	return len(value) < 8
}
