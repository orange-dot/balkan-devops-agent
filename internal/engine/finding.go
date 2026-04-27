package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Finding is the normalized audit contract shared by reports, CI, TUI, and explanations.
type Finding struct {
	ID                string   `json:"id"`
	RuleID            string   `json:"rule_id"`
	Agent             string   `json:"agent"`
	Title             string   `json:"title"`
	Severity          Severity `json:"severity"`
	Confidence        string   `json:"confidence,omitempty"`
	File              string   `json:"file"`
	Line              int      `json:"line,omitempty"`
	Evidence          string   `json:"evidence,omitempty"`
	Recommendation    string   `json:"recommendation"`
	Fingerprint       string   `json:"fingerprint"`
	Suppressed        bool     `json:"suppressed"`
	SuppressionReason string   `json:"suppression_reason,omitempty"`
}

// Result is the complete output from one audit run.
type Result struct {
	RunID      string            `json:"run_id"`
	Path       string            `json:"path"`
	StartedAt  time.Time         `json:"started_at"`
	DurationMS int64             `json:"duration_ms"`
	Findings   []Finding         `json:"findings"`
	Summary    map[Severity]int  `json:"summary"`
	ByAgent    map[string]int    `json:"by_agent"`
	Scanned    ScanSummary       `json:"scanned"`
	Metadata   map[string]string `json:"metadata,omitempty"`
}

// NewRunID returns a path-safe run identifier.
func NewRunID(start time.Time, path string) string {
	key := fmt.Sprintf("%s\x00%s", start.Format(time.RFC3339Nano), filepath.ToSlash(path))
	sum := sha256.Sum256([]byte(key))
	return fmt.Sprintf("%s-%s", start.UTC().Format("20060102-150405"), hex.EncodeToString(sum[:])[:8])
}

// Finalize sorts findings, assigns fingerprints, and computes summaries.
func (r *Result) Finalize() {
	sort.Slice(r.Findings, func(i, j int) bool {
		a := r.Findings[i]
		b := r.Findings[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.RuleID < b.RuleID
	})

	r.Summary = map[Severity]int{
		SeverityInfo:     0,
		SeverityLow:      0,
		SeverityMedium:   0,
		SeverityHigh:     0,
		SeverityCritical: 0,
	}
	r.ByAgent = make(map[string]int)

	for i := range r.Findings {
		r.Findings[i].File = filepath.ToSlash(r.Findings[i].File)
		if r.Findings[i].Fingerprint == "" {
			r.Findings[i].Fingerprint = Fingerprint(r.Findings[i])
		}
		if r.Findings[i].ID == "" {
			r.Findings[i].ID = strings.TrimPrefix(r.Findings[i].Fingerprint, "sha256:")
		}
		r.Summary[r.Findings[i].Severity]++
		r.ByAgent[r.Findings[i].Agent]++
	}
}

// Blocks reports whether any unsuppressed finding meets the threshold.
func (r Result) Blocks(threshold Severity) bool {
	return r.CountAtOrAbove(threshold) > 0
}

// CountAtOrAbove counts unsuppressed findings at or above threshold.
func (r Result) CountAtOrAbove(threshold Severity) int {
	if threshold == SeverityNever {
		return 0
	}
	count := 0
	for _, finding := range r.Findings {
		if !finding.Suppressed && finding.Severity.AtOrAbove(threshold) {
			count++
		}
	}
	return count
}

// Fingerprint computes a stable finding fingerprint for suppression and CI dedupe.
func Fingerprint(f Finding) string {
	key := fmt.Sprintf("%s\x00%s\x00%d\x00%s\x00%s", f.RuleID, filepath.ToSlash(f.File), f.Line, f.Title, f.Evidence)
	sum := sha256.Sum256([]byte(key))
	return "sha256:" + hex.EncodeToString(sum[:])
}
