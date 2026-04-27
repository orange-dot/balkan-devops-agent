# Standalone CLI/TUI Backlog

## Intent

Turn the Balkan DevOps Agents idea into a standalone Go CLI/TUI tool for local
and CI DevOps audits.

The VS Code extension can remain as a separate adapter later. This plan is for a
CLI-first workflow where the core product runs without VS Code, without a
network dependency, and without requiring an LLM for correctness.

Core principle:

```text
repository files -> deterministic checks -> normalized findings -> reports/TUI -> optional explanation
```

LLM/persona output must explain findings, not create the authoritative result.

## Product Shape

Target command surface:

```sh
balkan init
balkan doctor
balkan audit
balkan audit --path .
balkan audit --agent security
balkan audit --profile pr
balkan audit --format markdown,json,sarif
balkan audit --fail-on high
balkan explain findings.json
balkan tui
```

Initial stack:

- Go for the standalone engine and CLI.
- Cobra for commands.
- Bubble Tea for the full-screen TUI.
- Bubbles and Lip Gloss for TUI components/styling.
- Huh for short interactive forms such as `init`.
- GoReleaser later for release binaries.

## Adopted Runtime Concepts From `recon-ops`

`forks/platform/recon-ops-main` is a useful reference for runtime discipline,
not for copying recon functionality into the DevOps audit tool.

Adopted concepts:

- one core runtime that can later serve CLI, TUI, MCP, or web surfaces;
- profile-driven execution instead of flag-only workflows;
- a persistent local data directory for saved runs;
- run IDs that connect output, findings, and certificates;
- saved artifacts with checksums;
- operator-safety posture where automation assists review but does not escalate
  scope by itself.

Current MVP adoption:

- global `--data` flag, defaulting to `~/.balkan`;
- built-in profiles: `local`, `pr`, `ci`, `strict`;
- `audit --profile <name>` with explicit CLI flags taking precedence;
- `audit --save` and profiles that can save run artifacts;
- saved run layout:

```text
~/.balkan/
  runs/
    <run-id>/
      result.json
      result.json.sha256
      report.md
      report.md.sha256
      certificate.json
      certificate.json.sha256
```

Deferred:

- SQLite state store;
- event streaming for TUI/web;
- MCP surface;
- recon/domain scanning packs.

## Architecture

Proposed package layout:

```text
cmd/balkan/
  main.go

internal/engine/
  scanner.go
  runner.go
  finding.go

internal/checks/
  security/
  cleanup/
  ci/
  docker/
  terraform/
  node/

internal/report/
  json.go
  markdown.go
  sarif.go
  github_annotations.go

internal/config/
  config.go
  profiles.go
  suppressions.go

internal/audit/
  certificate.go
  trail.go

internal/tui/
  app.go
  findings_view.go
  finding_detail.go
  fix_preview.go

internal/explain/
  templates.go
  llm.go

internal/verify/
  policy.go
  properties.go
```

## Finding Model

The normalized finding is the main contract of the system.

Required fields:

- `id`: stable finding ID for a specific rule instance.
- `rule_id`: stable rule identifier.
- `agent`: logical agent/check pack, such as `security`, `cleanup`, `ci`.
- `title`: short human-readable finding name.
- `severity`: `info`, `low`, `medium`, `high`, `critical`.
- `confidence`: deterministic confidence level where useful.
- `file`: repository-relative path.
- `line`: optional line number.
- `evidence`: short excerpt or structured evidence.
- `recommendation`: deterministic remediation guidance.
- `fingerprint`: stable hash for suppression and CI dedupe.
- `suppressed`: boolean.
- `suppression_reason`: optional reason if suppressed.

Reports and CI decisions should be derived from this model, not from prose.

## Backlog

### P0: Product Specification

Deliverables:

- Define binary name, likely `balkan`.
- Define command surface and flags.
- Define `Finding` JSON schema.
- Define severity ordering.
- Define exit policy: `--fail-on info|low|medium|high|critical|never`.
- Define profiles: `local`, `pr`, `ci`, `strict`.
- Define suppression strategy.
- Define config file name and search order, likely `.balkan.yml`.

Definition of done:

- A `SPEC.md` or equivalent design doc exists.
- JSON examples exist for raw findings and summary output.
- Exit behavior is unambiguous.

### P1: Minimal CLI Engine

Deliverables:

- `balkan audit <path>` command. (MVP present)
- File scanner with include/exclude rules. (MVP present, simple skips)
- Concurrent file walking. (deferred)
- Rule runner interface. (MVP present)
- Deterministic rule results. (MVP present)
- JSON output. (MVP present)
- Markdown output. (MVP present)
- `--agent`. (MVP present, comma-separated)
- `--fail-on`. (MVP present)
- Basic summary table. (MVP present)
- `--profile`. (MVP present, inspired by `recon-ops`)
- `--data` and `--save`. (MVP present, inspired by `recon-ops`)

Definition of done:

- Runs locally on an arbitrary repo without network access.
- Produces stable JSON for the same input tree.
- Exits non-zero when findings meet `--fail-on`.

### P2: Initial Check Packs

Start with offline checks only.

Security pack:

- Secret-like values in committed files.
- Risky `.env` and `.env.example` patterns.
- GitHub Actions permissions set too broadly.
- Dockerfiles running as root.
- Suspicious private key material.

CI pack:

- GitHub Actions without timeouts.
- Unpinned third-party actions.
- Workflows with broad token permissions.
- Missing concurrency cancellation for PR workflows.
- Shell steps without `set -euo pipefail` where appropriate.

Docker pack:

- `latest` tag usage.
- Missing `HEALTHCHECK` for long-running services.
- Package manager cache left in final image.
- Root user in final stage.
- Secrets copied into image context.

Cleanup pack:

- Committed logs.
- Large generated artifacts.
- Build output checked into source folders.
- Temporary files and local run outputs.
- Duplicate or stale result artifacts.

Definition of done:

- At least 20 deterministic rules total.
- Each rule has fixture tests.
- Each rule has a stable `rule_id`.
- Each rule has a short deterministic remediation message.

### P3: Reporting

Deliverables:

- `--format json`.
- `--format markdown`.
- `--format sarif`.
- `--format github-annotations`.
- `--out`.
- Summary by severity.
- Summary by check pack/agent.
- Stable fingerprints for CI dedupe and suppressions.

Definition of done:

- SARIF imports into GitHub code scanning.
- Markdown is readable as a PR comment.
- JSON is suitable as a machine contract for TUI and explain commands.

### P4: TUI

Deliverables:

- `balkan tui`.
- Load latest run or run audit interactively.
- Findings list.
- Filter by severity, agent, rule, file.
- Detail pane with evidence and recommendation.
- Export current view.
- Optional fix preview view.

Design rule:

- The TUI must not own audit logic. It reads engine results and calls engine
  commands.

Definition of done:

- TUI can inspect a result set without rescanning.
- TUI can launch a scan and display findings.
- Keyboard interactions are documented in a help pane.

### P5: CI Integration

Deliverables:

- GitHub Action wrapper.
- PR comment mode.
- GitHub annotations mode.
- SARIF upload example.
- Artifact upload examples for `findings.json`, `findings.sarif`, and
  `summary.md`.
- Exit policy from config.

Definition of done:

- A minimal workflow can run:

```yaml
name: Balkan Audit
on:
  pull_request:
jobs:
  audit:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: orange-dot/balkan-devops-agent-action@v1
        with:
          fail-on: high
          format: sarif
```

### P6: Config and Policy

Deliverables:

- `balkan init`.
- `.balkan.yml`.
- Enable/disable rule packs.
- Rule severity overrides.
- Include/exclude globs.
- Suppression entries with reason and expiry.
- Profile support. (MVP present for built-in profiles only)
- Config validation.

Example:

```yaml
version: 1
profile: pr
fail_on: high
packs:
  security: true
  ci: true
  docker: true
  cleanup: false
suppressions:
  - fingerprint: "sha256:..."
    reason: "accepted legacy image until migration"
    expires: "2026-06-01"
```

Definition of done:

- Invalid config fails with actionable diagnostics.
- Suppressions affect blocking decisions but do not erase raw evidence.

### P7: Persona and Explanation Layer

Deliverables:

- `balkan explain findings.json`.
- Rule-based explanation templates first.
- Optional LLM provider later.
- Agent voice mapping:
  - `security` -> Mile-style explanation.
  - `cost` -> Sima-style explanation.
  - `cleanup` -> Steva-style explanation.
  - `debugging` -> Toza-style explanation.
  - `architecture` -> Zika-style explanation.
- Clear separation between verified finding and generated explanation.

Definition of done:

- Explanation cannot modify finding hashes, severity, or exit decisions.
- Output marks LLM-generated text as explanatory if an LLM provider is used.

### P8: Verification Lane

Borrowed posture from `forks/research/neuro-simbolic-main`:

- Keep smoke evidence and formal proof evidence separate.
- Do not claim formal verification unless the proof path is reproducible and
  covers the stated behavior.
- Treat deterministic checks as authority; explanations are non-authoritative.

Smoke path:

```sh
go test ./...
balkan audit --format json ./testdata/fixtures
```

Optional formal path:

```sh
cd validation
lake build
```

Good candidates for formal or property verification:

- Severity ordering is total and stable.
- `fail-on` decision is monotonic.
- If any unsuppressed finding severity is greater than or equal to threshold,
  exit code must be non-zero.
- Suppressed findings remain present in raw output and are excluded only from
  blocking decisions.
- Summary counts match raw findings.
- Explanation text cannot change finding hashes or decisions.
- Report generation does not drop non-suppressed findings.

Implementation levels:

- Level 1: Go unit tests and golden tests.
- Level 2: Go property tests for policy kernel.
- Level 3: Optional Lean proof for severity ordering and fail decision only.

Do not formalize:

- Full filesystem scanner.
- Regex correctness for all secret patterns.
- TUI behavior.
- LLM output.
- Full SARIF semantics.

Definition of done:

- Verification scope is documented.
- Claims distinguish tested, property-tested, and formally proven behavior.
- Run certificates hash config, rule set, raw findings, and reports.

### P9: Audit Trail and Certificates

Deliverables:

- Run certificate with hashes:
  - config hash
  - ruleset hash
  - input summary hash
  - raw findings hash
  - report hash
  - tool version
  - timestamp
- Optional local run history. (MVP present as file-backed runs)
- Hash-chain audit trail for repeated runs.

Definition of done:

- A CI artifact can prove which config and ruleset produced a report.
- A local user can compare two runs by certificate hash.

### P10: Packaging and Distribution

Deliverables:

- `go install` support.
- Version command.
- Release binaries for Linux, macOS, and Windows.
- Checksums.
- GoReleaser config.
- Homebrew tap later.
- GitHub Action wrapper later.

Definition of done:

- Users can install and run the CLI without cloning the repo.

## MVP Recommendation

First useful MVP:

1. `Finding` model and JSON schema.
2. `balkan audit`.
3. 10-15 deterministic rules across `security`, `ci`, and `docker`.
4. Markdown and JSON output.
5. `--fail-on`.
6. Test fixtures.
7. Run certificate.
8. No TUI.
9. No LLM.

Second milestone:

1. Bubble Tea TUI over existing JSON output.
2. SARIF output.
3. GitHub Action wrapper.
4. Suppression config.

Third milestone:

1. Explanation layer.
2. Optional LLM provider.
3. Formal/property verification lane for policy kernel.

## Open Questions

### Product Boundary

- Should this become a new repository/binary, or live in this fork initially
  under a new `cmd/balkan` tree?
- Should the existing VS Code extension remain untouched, or should this repo
  gradually become a monorepo with `extension/` and `cli/` areas?
- What is the final binary name: `balkan`, `balkan-devops`, or something else?

### Rule Scope

- Which packs are mandatory for MVP: `security`, `ci`, `docker`, `cleanup`, or
  a different first set?
- Should Terraform checks be included in MVP, or deferred until the scanner and
  reporting contracts are stable?
- Should checks be generic or opinionated around the author's senior DevOps
  practices?

### CI Behavior

- Should CI default to `fail-on high`, `fail-on critical`, or report-only?
- Should suppressed findings appear in PR comments by default?
- Should SARIF be first-class in MVP or milestone 2?

### Config and Suppressions

- Should suppressions use fingerprints only, inline comments only, or both?
- Should suppressions require an expiry date?
- Should severity overrides be allowed per rule, per path, or both?

### TUI

- Should TUI run scans itself, or only inspect saved result files at first?
- Should the first TUI include fix preview, or just findings navigation?
- Should TUI write suppressions interactively?

### Explanation Layer

- Should explanations start as deterministic templates only?
- Which LLM providers matter first, if any?
- Should persona voice be enabled by default, or opt-in with `--voice balkan`?
- How blunt should persona output be in CI comments?

### Formal Verification

- Is Lean acceptable as an optional proof lane, or should the project stay with
  Go property tests only until the policy kernel stabilizes?
- What exact claims do we want to prove first?
- Should proof artifacts be committed, generated in CI, or kept as optional
  developer evidence?
- How much complexity is acceptable before formal verification stops being worth
  the maintenance cost?

### Distribution

- Should the first release target only Linux/macOS, or include Windows from day
  one?
- Should the GitHub Action download a released binary or build from source?
- Should releases live under the fork namespace first?
