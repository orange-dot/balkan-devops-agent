package runstore

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/orange-dot/balkan-devops-agent/internal/engine"
	"github.com/orange-dot/balkan-devops-agent/internal/report"
)

// SavedRun describes persisted audit artifacts.
type SavedRun struct {
	RunID           string `json:"run_id"`
	Dir             string `json:"dir"`
	ResultPath      string `json:"result_path"`
	ReportPath      string `json:"report_path"`
	CertificatePath string `json:"certificate_path"`
}

// Certificate binds a run to its persisted artifacts.
type Certificate struct {
	RunID        string    `json:"run_id"`
	Path         string    `json:"path"`
	Tool         string    `json:"tool"`
	ToolVersion  string    `json:"tool_version"`
	StartedAt    time.Time `json:"started_at"`
	SavedAt      time.Time `json:"saved_at"`
	Findings     int       `json:"findings"`
	ResultSHA256 string    `json:"result_sha256"`
	ReportSHA256 string    `json:"report_sha256"`
}

// Save writes a complete local run record under dataDir/runs/<run_id>/.
func Save(dataDir string, result *engine.Result, toolVersion string) (*SavedRun, error) {
	if dataDir == "" {
		return nil, fmt.Errorf("data directory is required")
	}
	if result == nil {
		return nil, fmt.Errorf("result is required")
	}
	if result.RunID == "" {
		return nil, fmt.Errorf("result has empty run id")
	}

	runDir := filepath.Join(dataDir, "runs", result.RunID)
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		return nil, fmt.Errorf("creating run directory: %w", err)
	}

	resultData, err := report.JSON(result)
	if err != nil {
		return nil, err
	}
	reportData, err := report.Markdown(result, report.MarkdownOptions{ShowPassed: true})
	if err != nil {
		return nil, err
	}

	resultPath := filepath.Join(runDir, "result.json")
	reportPath := filepath.Join(runDir, "report.md")
	if err := writeWithChecksum(resultPath, resultData); err != nil {
		return nil, err
	}
	if err := writeWithChecksum(reportPath, reportData); err != nil {
		return nil, err
	}

	cert := Certificate{
		RunID:        result.RunID,
		Path:         result.Path,
		Tool:         "balkan",
		ToolVersion:  toolVersion,
		StartedAt:    result.StartedAt,
		SavedAt:      time.Now().UTC(),
		Findings:     len(result.Findings),
		ResultSHA256: sha256Hex(resultData),
		ReportSHA256: sha256Hex(reportData),
	}
	certData, err := json.MarshalIndent(cert, "", "  ")
	if err != nil {
		return nil, err
	}

	certPath := filepath.Join(runDir, "certificate.json")
	if err := writeWithChecksum(certPath, certData); err != nil {
		return nil, err
	}

	return &SavedRun{
		RunID:           result.RunID,
		Dir:             runDir,
		ResultPath:      resultPath,
		ReportPath:      reportPath,
		CertificatePath: certPath,
	}, nil
}

func writeWithChecksum(path string, data []byte) error {
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	line := fmt.Sprintf("%s  %s\n", sha256Hex(data), filepath.Base(path))
	if err := os.WriteFile(path+".sha256", []byte(line), 0o644); err != nil {
		return fmt.Errorf("writing checksum for %s: %w", path, err)
	}
	return nil
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
