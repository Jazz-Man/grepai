---
# grepai-w3hg
title: Research watch config options and write reference doc
status: completed
type: task
priority: normal
created_at: 2026-11-28T13:04:10Z
updated_at: 2026-11-28T13:11:37Z
---

Trace every .grepai/config.yaml watch.* key to its consumption site (debounce, rpg_* timings, discover_worktrees, last_index_time), document mechanics and tuning in grepai-watch-options.md at repo root for the skill-maintenance agent.

## Summary of Changes

- Added grepai-rpg-watch-options.md at the repo root (English): every rpg.* and watch.* key traced to its consumption site with file:line, validation order (applyDefaults before validation), debounce mechanics, last_index_time gate, RPG realtime worker model, discover_worktrees lifecycle, restart table, tuning recipes, list of statements missing from the reference skill, and a Not verified section.
- No source code changed. Read-only research.
