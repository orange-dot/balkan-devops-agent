package runstore

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/orange-dot/balkan-devops-agent/internal/engine"
)

func TestSaveWritesRunArtifacts(t *testing.T) {
	result := &engine.Result{
		RunID:     "20260427-120000-testabcd",
		Path:      ".",
		StartedAt: time.Date(2026, 4, 27, 12, 0, 0, 0, time.UTC),
		Summary: map[engine.Severity]int{
			engine.SeverityInfo:     0,
			engine.SeverityLow:      0,
			engine.SeverityMedium:   0,
			engine.SeverityHigh:     0,
			engine.SeverityCritical: 0,
		},
		ByAgent: map[string]int{},
	}

	saved, err := Save(t.TempDir(), result, "test")
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	for _, path := range []string{
		saved.ResultPath,
		saved.ResultPath + ".sha256",
		saved.ReportPath,
		saved.ReportPath + ".sha256",
		saved.CertificatePath,
		saved.CertificatePath + ".sha256",
	} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("expected artifact %s: %v", filepath.Base(path), err)
		}
	}
}
