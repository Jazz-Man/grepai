---
# grepai-nzox
title: 'Config validation: strict load, validate command, MCP errors'
status: in-progress
type: feature
created_at: 2026-11-28T14:58:35Z
updated_at: 2026-11-28T14:58:35Z
---

Project config (.grepai/config.yaml of the current project) must be validated as a whole.

Scope:
- new CLI command that validates the config file and reports every invalid option
- every other command except init reports the same errors (the loader is the single gate)
- MCP tools return an error when the project config is invalid

- [ ] Survey how each option is consumed: which values really fail or misbehave today
- [ ] config package: unknown-key detection, aggregated validation, Load gate (tests first)
- [ ] cli: config validate command (tests first)
- [ ] Audit tolerant config.Load call sites in cli/ and mcp/ so errors surface
- [ ] MCP: tools return an error result on invalid config (test)
- [ ] Docs: cli.md, configuration.md, CHANGELOG, navigation
- [ ] Owner runs: tests, lint, build + install, check on the real project
