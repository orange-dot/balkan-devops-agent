package report

import (
	"bytes"
	"fmt"
	"sort"

	"github.com/orange-dot/balkan-devops-agent/internal/engine"
)

// MarkdownOptions controls Markdown rendering.
type MarkdownOptions struct {
	ShowPassed bool
}

// Markdown renders an audit result as a human-readable report.
func Markdown(result *engine.Result, opts MarkdownOptions) ([]byte, error) {
	var buf bytes.Buffer

	fmt.Fprintf(&buf, "# Balkan DevOps Audit\n\n")
	fmt.Fprintf(&buf, "- Run ID: `%s`\n", result.RunID)
	fmt.Fprintf(&buf, "- Path: `%s`\n", result.Path)
	fmt.Fprintf(&buf, "- Files scanned: `%d`\n", result.Scanned.Files)
	fmt.Fprintf(&buf, "- Findings: `%d`\n", len(result.Findings))
	fmt.Fprintf(&buf, "- Duration: `%dms`\n\n", result.DurationMS)

	writeSeveritySummary(&buf, result)
	writeAgentSummary(&buf, result)

	if len(result.Findings) == 0 {
		if opts.ShowPassed {
			fmt.Fprintf(&buf, "No findings.\n")
		}
		return buf.Bytes(), nil
	}

	fmt.Fprintf(&buf, "## Findings\n\n")
	for _, finding := range result.Findings {
		fmt.Fprintf(&buf, "### %s\n\n", finding.Title)
		fmt.Fprintf(&buf, "- Rule: `%s`\n", finding.RuleID)
		fmt.Fprintf(&buf, "- Agent: `%s`\n", finding.Agent)
		fmt.Fprintf(&buf, "- Severity: `%s`\n", finding.Severity)
		fmt.Fprintf(&buf, "- File: `%s`\n", finding.File)
		if finding.Line > 0 {
			fmt.Fprintf(&buf, "- Line: `%d`\n", finding.Line)
		}
		if finding.Evidence != "" {
			fmt.Fprintf(&buf, "- Evidence: `%s`\n", finding.Evidence)
		}
		fmt.Fprintf(&buf, "- Recommendation: %s\n", finding.Recommendation)
		fmt.Fprintf(&buf, "- Fingerprint: `%s`\n\n", finding.Fingerprint)
	}

	return buf.Bytes(), nil
}

func writeSeveritySummary(buf *bytes.Buffer, result *engine.Result) {
	fmt.Fprintf(buf, "## Severity Summary\n\n")
	fmt.Fprintf(buf, "| Severity | Count |\n")
	fmt.Fprintf(buf, "|---|---:|\n")
	for _, severity := range []engine.Severity{
		engine.SeverityCritical,
		engine.SeverityHigh,
		engine.SeverityMedium,
		engine.SeverityLow,
		engine.SeverityInfo,
	} {
		fmt.Fprintf(buf, "| `%s` | %d |\n", severity, result.Summary[severity])
	}
	fmt.Fprintf(buf, "\n")
}

func writeAgentSummary(buf *bytes.Buffer, result *engine.Result) {
	if len(result.ByAgent) == 0 {
		return
	}
	agents := make([]string, 0, len(result.ByAgent))
	for agent := range result.ByAgent {
		agents = append(agents, agent)
	}
	sort.Strings(agents)

	fmt.Fprintf(buf, "## Agent Summary\n\n")
	fmt.Fprintf(buf, "| Agent | Count |\n")
	fmt.Fprintf(buf, "|---|---:|\n")
	for _, agent := range agents {
		fmt.Fprintf(buf, "| `%s` | %d |\n", agent, result.ByAgent[agent])
	}
	fmt.Fprintf(buf, "\n")
}
