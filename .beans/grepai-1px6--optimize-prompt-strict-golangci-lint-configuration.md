---
# grepai-1px6
title: 'Optimize prompt: strict golangci-lint configuration'
status: completed
type: task
priority: normal
created_at: 2026-11-29T09:28:36Z
updated_at: 2026-11-29T09:35:26Z
---

Turn the owner's draft instructions (strictest adequate golangci-lint rules for grepai: performance and security first, API misuse second, warn to error and info to warning, false-positive policy) into a production-ready prompt, grounded in verified facts about the installed linter (v2.15.0), the current .golangci.yml and the wiring in Makefile and CI.

## Summary of Changes

Delivered in chat: an optimized prompt (English) for the strict golangci-lint configuration task. 1,772 words against 207 in the draft. Sections: context with measured facts, task, four priority tiers, severity, false positives, procedure, eight decisions with defaults, acceptance, self-review, output format, constraints.

Read-only measurements behind it (scratch files under `$TMPDIR`; no repository file changed):

- golangci-lint v2.15.0 locally and in CI (`.github/workflows/ci.yml`). 115 linters, 34 with autofix, 3 deprecated (exhaustruct, gomodguard, wsl).
- Baseline `golangci-lint run ./...`: 0 issues; `warn-unused: true` reports 7 unused exclusions.
- gosec: on a scratch file the project config reports G306 only; the same config without `gosec.excludes` and presets also reports G304 and G302.
- Severity: `severity.default` accepts error, warn, warning, info and relabels findings only; one finding exits 1 whatever the label.
- Raw run with every linter, no exclusions: 15,566 findings from 67 linters, 8,596 in tests. The 7 files behind `//go:build treesitter` have none.
- `golangci-lint config` has `path` and `verify` only. `golangci.jsonschema.json` is the SchemaStore schema.

Choices made for the owner, flagged in the reply: prompt in English; a third tier ("other correctness") added between API misuse and style; `linters.default: all` with a disable list as the default shape.

## Follow-ups offered, not created

- A bean for the lint configuration itself; the agent that runs the prompt creates it.
- Storing the prompt in a file, if the chat copy is not enough.
