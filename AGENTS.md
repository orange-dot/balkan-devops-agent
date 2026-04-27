# Repository Guidelines

## Project Structure & Module Organization

This repository is a VS Code extension for Balkan DevOps chat agents and exporter commands for other AI coding tools.

- `src/`: TypeScript source for the extension, agent definitions, and generators.
- `src/agents.ts`: canonical in-code agent definitions used by handlers and generators.
- `src/extension.ts`: VS Code activation, chat participant registration, and command wiring.
- `src/*-generator.ts`: integration generators for Amazon Q/Kiro, Claude Code, Antigravity, Codex, and Cursor.
- `package.json`: VS Code contribution metadata, command declarations, scripts, and extension identity.
- `knowledge/<agent>/`: Markdown knowledge base loaded into generated agent artifacts.
- `assets/agents/`: per-agent SVG icons; `assets/icon.*` are extension marketplace icons.
- `docs/`: GitHub Pages documentation.
- `eval/`: local and CI evaluation harness for prompt quality.
- `out/`: compiled JavaScript and source maps. This directory is tracked; update it when changing `src/`.

Keep generated integration files outside this repo unless the task explicitly asks to commit project-level generated output such as `.codex/agents/` or a project `AGENTS.md` in a target workspace.

## Fork & Remote Policy

Work only on this fork. The expected remote is:

```sh
git remote -v
# origin  https://github.com/orange-dot/balkan-devops-agent.git
```

Do not add or push to an `upstream` remote unless the user explicitly asks for it. Development for Codex integration should happen on `codex-integration` or a branch based from it.

## Build, Test, and Development Commands

- `npm install`: install dependencies after a fresh clone.
- `npm run compile`: compile TypeScript from `src/` to `out/`; run this after source edits.
- `npm run watch`: compile continuously while developing in VS Code.
- `npm run lint`: run ESLint over `src/` if an ESLint config is present or added.
- `npm run package`: build a `.vsix` package with `vsce`.
- `npm run publish`: publish through `vsce`; do not run unless explicitly requested.
- `node eval/run-eval.mjs --static`: run the free static prompt/structure eval.
- `node eval/run-eval.mjs --live --judge --agents sima`: run a focused live eval through the configured provider.
- `node eval/run-eval.mjs --all`: full eval sweep; may require auth and external model access.
- `cd docs && python3 -m http.server 8000`: preview docs locally.

There is currently no `test` script in `package.json`. Treat `npm run compile` plus targeted eval commands as the default verification path unless tests are added.

## Coding Style & Naming Conventions

- Use TypeScript strict mode and the existing ES2022/Node16 module settings from `tsconfig.json`.
- Match the existing style: double quotes, semicolons, `async` VS Code command handlers, and concise helper functions.
- Keep extension code comments in English.
- Keep agent prompts, generated user-facing agent text, and command labels in Serbian unless a task says otherwise.
- Preserve existing agent IDs and command IDs; changing them is a breaking change for users and VS Code contribution metadata.
- Prefer small changes in the relevant generator file over broad rewrites across all integrations.
- Do not hand-edit `out/` as source; edit `src/`, run `npm run compile`, and review the generated diff.

## Agent and Generator Changes

When adding or materially changing an agent, keep these surfaces in sync:

- `src/agents.ts`: agent definition, role, character, prompt, and icon name.
- `package.json`: `contributes.chatParticipants` entry, sample questions, icon path, and command metadata if needed.
- `assets/agents/<agent>.svg`: marketplace/chat icon asset for new agents.
- `knowledge/<agent>/`: practical Markdown knowledge base when the agent needs domain grounding.
- `src/*-generator.ts`: routing text, generated artifact format, and any agent lists that are not derived directly from `AGENTS`.
- `README.md`, `docs/index.html`, and `docs/UPDATES.md`: update public docs when behavior, install flow, or agent roster changes.
- `eval/test-cases.mjs`: add or adjust eval cases for prompt behavior changes.

For generator work, verify both the source behavior and the generated artifact text. Generated files should be deterministic and should not overwrite user files without an explicit confirmation in the VS Code command flow.

## Testing Guidelines

Use the narrowest useful verification:

- Source-only extension changes: run `npm run compile`.
- Generator changes: run `npm run compile` and inspect the generated string paths or command behavior touched by the change.
- Prompt, routing, or knowledge changes: run `npm run compile` and `node eval/run-eval.mjs --static`; run focused live evals when auth/model access is available.
- Docs-only changes: preview `docs/` locally if layout or navigation changes.
- Packaging changes: run `npm run package` before release-related work.

Do not assume networked eval providers or marketplace publishing are available. If a verification step needs auth, token scopes, or network access, state that clearly.

## Commit & Pull Request Guidelines

Use short Conventional Commit-style messages:

- `feat: add Codex project agent export`
- `fix: keep package contributions in sync`
- `docs: update Codex install instructions`
- `test: add eval coverage for routing`
- `chore: refresh compiled output`

Pull requests should describe:

- affected integration surface, such as VS Code chat, Codex, Cursor, or eval;
- user-visible behavior changes;
- verification commands run;
- any generated files intentionally included in the diff.

