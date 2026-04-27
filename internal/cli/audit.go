package cli

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/orange-dot/balkan-devops-agent/internal/checks"
	"github.com/orange-dot/balkan-devops-agent/internal/engine"
	"github.com/orange-dot/balkan-devops-agent/internal/profile"
	"github.com/orange-dot/balkan-devops-agent/internal/report"
	"github.com/orange-dot/balkan-devops-agent/internal/runstore"
	"github.com/spf13/cobra"
)

type auditOptions struct {
	path       string
	profile    string
	format     string
	outPath    string
	failOn     string
	agent      string
	maxBytes   int64
	saveRun    bool
	showPassed bool
}

func newAuditCommand() *cobra.Command {
	opts := auditOptions{
		path:     ".",
		profile:  "local",
		format:   "markdown",
		failOn:   "never",
		maxBytes: 1024 * 1024,
	}

	cmd := &cobra.Command{
		Use:   "audit [path]",
		Short: "Run deterministic local DevOps audit checks",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				opts.path = args[0]
			}
			return runAudit(cmd, opts)
		},
	}

	cmd.Flags().StringVar(&opts.path, "path", opts.path, "path to scan")
	cmd.Flags().StringVar(&opts.profile, "profile", opts.profile, "built-in audit profile: local, pr, ci, strict")
	cmd.Flags().StringVar(&opts.format, "format", opts.format, "output format: markdown or json")
	cmd.Flags().StringVar(&opts.outPath, "out", "", "write report to file instead of stdout")
	cmd.Flags().StringVar(&opts.failOn, "fail-on", opts.failOn, "exit non-zero on severity: info, low, medium, high, critical, never")
	cmd.Flags().StringVar(&opts.agent, "agent", "", "run only selected check pack(s), comma-separated: security, ci, docker, cleanup")
	cmd.Flags().Int64Var(&opts.maxBytes, "max-bytes", opts.maxBytes, "maximum file size to inspect")
	cmd.Flags().BoolVar(&opts.saveRun, "save", opts.saveRun, "persist result.json, report.md, checksums, and certificate under --data")
	cmd.Flags().BoolVar(&opts.showPassed, "show-passed", false, "include a success message when no findings are present")

	return cmd
}

func runAudit(cmd *cobra.Command, opts auditOptions) error {
	if err := applyAuditProfile(cmd, &opts); err != nil {
		return err
	}

	format := strings.ToLower(strings.TrimSpace(opts.format))
	failOn, err := engine.ParseSeverityThreshold(opts.failOn)
	if err != nil {
		return err
	}

	registry := checks.DefaultRegistry()
	selected, err := registry.SelectAgents(splitAgents(opts.agent))
	if err != nil {
		return err
	}

	runner := engine.Runner{
		Checks: selected,
		Scanner: engine.Scanner{
			MaxFileBytes: opts.maxBytes,
		},
	}

	result, err := runner.Run(context.Background(), opts.path)
	if err != nil {
		return err
	}

	if opts.saveRun {
		saved, err := runstore.Save(dataDir, result, Version())
		if err != nil {
			return err
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "saved run %s to %s\n", saved.RunID, saved.Dir)
	}

	var data []byte
	switch format {
	case "json":
		data, err = report.JSON(result)
	case "markdown", "md":
		data, err = report.Markdown(result, report.MarkdownOptions{ShowPassed: opts.showPassed})
	default:
		return fmt.Errorf("unsupported output format %q", opts.format)
	}
	if err != nil {
		return err
	}

	if opts.outPath != "" {
		if err := os.WriteFile(opts.outPath, data, 0o644); err != nil {
			return fmt.Errorf("writing report: %w", err)
		}
	} else {
		if _, err := cmd.OutOrStdout().Write(data); err != nil {
			return err
		}
	}

	if result.Blocks(failOn) {
		return fmt.Errorf("audit found %d finding(s) at or above %s", result.CountAtOrAbove(failOn), failOn)
	}

	return nil
}

func applyAuditProfile(cmd *cobra.Command, opts *auditOptions) error {
	prof, err := profile.Resolve(opts.profile)
	if err != nil {
		return err
	}

	flags := cmd.Flags()
	if !flags.Changed("format") {
		opts.format = prof.Format
	}
	if !flags.Changed("fail-on") {
		opts.failOn = prof.FailOn
	}
	if !flags.Changed("max-bytes") {
		opts.maxBytes = prof.MaxBytes
	}
	if !flags.Changed("save") {
		opts.saveRun = prof.SaveRun
	}
	if !flags.Changed("agent") {
		opts.agent = strings.Join(prof.Agents, ",")
	}
	return nil
}

func splitAgents(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	agents := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			agents = append(agents, part)
		}
	}
	return agents
}
