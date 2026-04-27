package engine

import (
	"fmt"
	"strings"
)

// Severity is the blocking order used by audit results and CI decisions.
type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityLow      Severity = "low"
	SeverityMedium   Severity = "medium"
	SeverityHigh     Severity = "high"
	SeverityCritical Severity = "critical"
	SeverityNever    Severity = "never"
)

var severityRank = map[Severity]int{
	SeverityInfo:     1,
	SeverityLow:      2,
	SeverityMedium:   3,
	SeverityHigh:     4,
	SeverityCritical: 5,
	SeverityNever:    6,
}

// ParseSeverity parses a finding severity.
func ParseSeverity(value string) (Severity, error) {
	sev := Severity(strings.ToLower(strings.TrimSpace(value)))
	switch sev {
	case SeverityInfo, SeverityLow, SeverityMedium, SeverityHigh, SeverityCritical:
		return sev, nil
	default:
		return "", fmt.Errorf("unsupported severity %q", value)
	}
}

// ParseSeverityThreshold parses a fail-on threshold.
func ParseSeverityThreshold(value string) (Severity, error) {
	sev := Severity(strings.ToLower(strings.TrimSpace(value)))
	if sev == "" {
		return SeverityNever, nil
	}
	if sev == SeverityNever {
		return sev, nil
	}
	return ParseSeverity(string(sev))
}

// AtOrAbove reports whether severity should block for threshold.
func (s Severity) AtOrAbove(threshold Severity) bool {
	if threshold == SeverityNever {
		return false
	}
	return severityRank[s] >= severityRank[threshold]
}
