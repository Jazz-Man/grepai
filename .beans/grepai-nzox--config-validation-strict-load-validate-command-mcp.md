---
# grepai-nzox
title: 'Config validation: strict load, validate command, MCP errors'
status: completed
type: feature
priority: normal
created_at: 2026-11-28T14:58:35Z
updated_at: 2026-11-28T15:33:29Z
---

Project config (.grepai/config.yaml of the current project) must be validated as a whole.

Scope:
- new CLI command that validates the config file and reports every invalid option
- every other command except init reports the same errors (the loader is the single gate)
- MCP tools return an error when the project config is invalid

- [x] Survey how each option is consumed: which values really fail or misbehave today
- [x] config package: unknown-key detection, aggregated validation, Load gate (tests first)
- [x] cli: config validate command (tests first)
- [x] Audit tolerant config.Load call sites in cli/ and mcp/ so errors surface (refs, trace/refs/stats MCP tools, worktree discovery and FindProjectRoot fallback)
- [x] MCP: tools return an error result on invalid config (test)
- [x] Docs: cli.md, configuration.md, mcp.md, git-worktrees.md, CHANGELOG, navigation
- [x] Tests: one clean native `make test-ast` run by the owner after the fix, all 17 packages ok. The one failure it had before (grepai_refs_graph had no config check; its handler does not delegate to handleRefsByKind) is fixed
- [x] Owner runs: build + install, check on the real project

## Notes

- Verification done by the assistant: LSP diagnostics (no compiler errors in touched files), gofmt clean, `make lint` on the final state 0 issues, throwaway probe loading the real project config and 14 sample configs through `config.Load` (real config passes).
- Assistant ran `make test-ast` in the sandbox after the fix: 1798 PASS, 17 FAIL, every one at `git init` (`.git: Operation not permitted`), which the sandbox forbids; all of them pass in the owner's native run. Not run: `make build`, `make install`.
- Behavior changes to review: unknown keys are errors everywhere; values outside the documented sets for chunking.strategy and framework_processing.mode are errors (were silent fallbacks); worktree discovery no longer re-seeds a linked worktree whose config exists but is invalid.
- Deliberately not validated: endpoint reachability, API key or DSN presence, external_gitignore existence, dimensions <= 0, negative watch.debounce_ms, boost factors, version, ~/.grepai/workspace.yaml.

## Summary of Changes

- `config.Load` is the single gate. It rejects unknown options at any depth (a walk of the parsed YAML against the struct tags) and invalid values, and lists every problem at once (`config/validate.go`). `ValidateWatchConfig` and `ValidateRPGConfig` keep their API on top of `watchProblems` and `rpgProblems`.
- Value rules, each mirroring what the consumer does with the value: `embedder.provider`, `store.backend`, `chunking.strategy` and `framework_processing.mode` when set; `chunking.custom_extensions` entries need a leading dot; `trace.enabled_languages` entries must be lowercase dotted extensions; the existing `watch.rpg_*` and `rpg` ranges.
- New command `grepai config validate` (`cli/config.go`).
- `grepai refs` loads the config. The MCP `trace`, `refs` and `stats` tools report an invalid project config through `loadProjectConfig`; a missing config file stays allowed for them.
- Worktrees: `FindProjectRoot` names the problem of the main worktree's config, auto-init reports the real reason, and discovery seeds only worktrees without a config file.
- Docs: `configuration.md` (How Loading Works), `cli.md`, `mcp.md`, `git-worktrees.md`, `CHANGELOG.md`, command order in `navigation.ts`.
- Tests: `config/validate_test.go`, `cli/config_test.go`, `mcp/server_config_test.go`, additions to `cli/refs_test.go`, `cli/watch_worktree_discovery_test.go`, `config/config_worktree_test.go`.
- Verification: `make lint` 0 issues; native `make test-ast` green for all 17 packages; `make build`, `make install` and `grepai config validate` on the real project answer valid. Not exercised natively: the error path of the installed binary, MCP end to end.

## Follow-ups offered, not created

- Plugin `grepai-init` skill could end with `grepai config validate` (lives in the plugin repository).
- `mcp/instructions.md` could tell agents what an `invalid configuration` tool error means.
- `AGENTS.md` lists four CLI commands; `config validate` could join them.
- Not validated on purpose: `dimensions <= 0`, negative `watch.debounce_ms`, boost factors, `version`, `~/.grepai/workspace.yaml`.
