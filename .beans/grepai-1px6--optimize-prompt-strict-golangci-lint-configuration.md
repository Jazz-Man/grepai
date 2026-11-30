---
# grepai-1px6
title: 'Optimize prompt: strict golangci-lint configuration'
status: in-progress
type: task
priority: normal
created_at: 2026-11-29T09:28:36Z
updated_at: 2026-11-30T09:50:32Z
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


- Storing the prompt: done, see the section "Prompt" below.

## Prompt

Stored at the request of the owner on 2026-11-29. This bean tracks the lint configuration work; its checklist is in the last section.

```markdown
<context>
grepai (/Users/vasilsokolik/tools/grepai) is a Go CLI for semantic code search: 291 Go files, 157 of them tests, module `github.com/yoanbernabeu/grepai`, `go 1.27.3`. No testify, ginkgo or go-cmp in go.mod. Branch `feature/lint`, HEAD 1fe67a1.

The linter is golangci-lint v2.15.0 (Homebrew). CI pins the same version: `.github/workflows/ci.yml` runs `golangci/golangci-lint-action@v9` with `version: v2.15.0` and `args: --timeout=5m`. `make lint` runs `golangci-lint run ./...`.

Measured on 2026-11-29 with that version. Re-check a fact before a step depends on it.
- `.golangci.yml` (version "2") enables 9 of the 115 linters: the standard five (errcheck, govet, ineffassign, staticcheck, unused) plus bodyclose, gosec, misspell, unconvert. govet: `enable-all: true` minus `shadow`, `fieldalignment`. staticcheck: `all` minus QF1001, QF1003, QF1012, ST1005.
- `linters.exclusions.warn-unused` is `true`.
- `make lint` prints `0 issues` and 7 unused exclusions: paths `third_party$`, `builtin$`, `examples$` (linters and formatters) and the rule `gochecknoinits` for `cmd/`.
- gosec findings hidden today: the presets `common-false-positives` and `legacy` cover G103, G204, G304, G301, G302, G307, G104; `gosec.excludes` lists G104, G304, G122, G602, G703. On a scratch file with three violations the project config reports one (G306); the same config without those exclusions reports all three.
- errcheck and gosec are off for every `_test.go` file.
- No build tags in the config, the Makefile or CI. 7 files sit behind `//go:build treesitter` (AST chunker and extractors), 2 behind `!treesitter`. The all-linter run below reports nothing in those 7 files.
- `issues.max-issues-per-linter: 50` and `max-same-issues: 10` cut what a run prints.
- One raw run, every linter at default settings, no exclusions: 15,566 findings from 67 linters, 8,596 in tests. The deprecated wsl (4,417) and exhaustruct (1,325), plus nlreturn (1,194), paralleltest (1,053) and wsl_v5 (828), make 8,817 of them. gosec 393, modernize 97, nolintlint 2.
- 34 linters have autofix (`autoFix: true` in the catalogue). Deprecated: exhaustruct, gomodguard, wsl.
- Severity: `severity.default` (top level) accepts `error`, `warn`, `warning`, `info` and relabels every finding, gosec's own `medium` included. `severity.rules` overrides it per linter. The label does not change the exit code: a single finding exits 1.
- `golangci-lint config` has two subcommands, `path` and `verify`. `golangci.jsonschema.json` in the repo root is the SchemaStore copy (`$id: https://json.schemastore.org/golangci-lint.json`).

Sources of truth. What you remember about a linter's rules or option names does not count until one of these confirms it:
- `golangci-lint help linters --json`: name, description, autofix, deprecation, upstream URL of each linter.
- `golangci.jsonschema.json`: every settings key that exists.
- https://golangci-lint.run/docs/linters/ (list), https://golangci-lint.run/docs/linters/configuration/ (settings), https://golangci-lint.run/docs/linters/false-positives/ (exclusions).
</context>

<task>
Write a `.golangci.yml` that runs the strictest adequate set of linters on all Go code of this module, and make `make lint` pass with it.
</task>

<priorities>
Sort every linter, and every sub-rule of a composite linter (gosec rule IDs, staticcheck checks, govet analyzers, gocritic checks, revive rules), into one tier:
1. Security and performance.
2. Misuse of an API: a package, function or method used against its contract (a wrong printf verb, a deprecated call, `==` where `errors.Is` belongs, a missing context, an unclosed body).
3. Other correctness: bugs, swallowed errors, races, leaks.
4. Style: naming, layout, comments, complexity thresholds.

Strictest adequate means:
- Tiers 1 to 3 are on. One rule goes off only with a written reason of one of two kinds: what it checks does not apply to this project, or its measured findings are all false positives of one kind and <false_positives> offers no narrower exclusion.
- Tier 4 is on when the linter can fix its own findings (`autoFix: true`): the fixer does the work. It is also on when the rule is objective without a fixer. It is off when it encodes taste and has no fixer (line length, variable name length, complexity thresholds). List what stays off and why.
- Deprecated linters are off; their replacements are used.
- Autofix is a plus: at equal coverage, pick the linter that has it. A finding count is never a reason to switch a linter off.
- Enable now, disable later on evidence. Measure a rule before you judge it noisy.
- No enabled rule is advisory. Every finding fails the run.
</priorities>

<severity>
The owner's rule: a warning is an error, an info is a warning. Here every finding already fails the run, so the rule is about labels. Set `severity.default: error`. Add a `severity.rules` entry with `severity: warning` only for the linters the owner names in decision 5.
</severity>

<false_positives>
Take the first option that works, and write the reason next to the exclusion:
1. Change the code, if the new code is as clear as the old.
2. Configure the linter: switch off that one check or rule, or move one threshold.
3. `linters.exclusions.rules` with as many of `linters`, `path`, `text`, `source` as apply. A gosec rule matches on the `G304: ` prefix of its text.
4. `//nolint:<linter> // reason` on that line.

Never: a bare `//nolint`, a file-wide directive, a path-only exclusion for a tier 1 or 2 linter, a preset kept without listing what it hides.

Enable `nolintlint` and set it to demand the linter name and an explanation (option names: the schema).

Audit the four exclusion presets; the false-positives page tabulates what each one hides. `comments` is tier 4 and can stay. Every other entry gets a row in the decision table.
</false_positives>

<procedure>
Send the eight questions in <decisions> in one message first. Then:
1. Inventory. Read `.golangci.yml` and `git diff -- .golangci.yml`. Give each of the 115 linters a row: tier, autofix, deprecated, decision, reason.
2. Measure. Run all linters once for raw counts: a scratch config outside the repo (`version: "2"`, `linters.default: all`, no exclusions), flags `--max-issues-per-linter 0 --max-same-issues 0 --output.json.path=<file>`, then group the JSON by linter. Fall back to `--enable-only <name>` for a linter that fails. Read a sample of each linter's findings and sort it: true positive, false positive, style.
3. Decide. Fill the table. For each tier 1 and 2 rule that reports nothing, write the snippet that would trigger it.
4. Write the config. A comment on every non-default decision, with the tier and the reason. The reasons live in the config; there is no second document.
5. Close the findings in code, one linter at a time (owner, 2026-11-29). Enable the linter in the config, run `golangci-lint run --fix` and `golangci-lint fmt`, read the diff, and move to the next. Linters with autofix come first: the fixer does the work. Then the rest by hand, tier by tier. After each linter, build with and without the `treesitter` tag and run `make lint`. After each tier, run `make test-ast`; if it breaks, the linters of that tier are the suspects.
6. Verify (<acceptance>).
7. Report (<output_format>).

Track the work in a bean. This repo uses beans, not todo lists; look for an existing bean first.
</procedure>

<decisions>
A default is what runs without an answer.
1. Scope behind build tags. Lint the 7 `treesitter` files? Default: yes. `make lint` runs twice, the second time with `--build-tags treesitter`. Local only: CI is not touched (owner, 2026-11-29). Report the wall time.
2. Who changes the code. Answered by the owner on 2026-11-29: agents do, both ways. Real defects (tiers 1 to 3) are fixed by hand and with autofix. Every finding that its linter can fix itself is fixed by autofix, style included. The size of the diff is no objection.
3. Enable list or disable list. Default: `linters.default: all` plus a `disable` list with a reason per entry. After a `brew upgrade`, a new linter can fail locally before CI's version moves. The alternative, an explicit `enable` list, does not change with the tool.
4. Tests. The same strictness as production code? Default: yes, with one path exclusion per rule that means nothing in a test.
5. Informational linters, for <severity>. Which linters are hints for you? Default: none.
6. The 7 dead exclusions that `warn-unused` flags. Default: delete them. The alternative is to keep them for directories this fork does not have, and accept the warnings.
7. Rules off today: gosec G103, G104, G122, G204, G301, G302, G304, G307, G602, G703; govet `shadow`, `fieldalignment`; staticcheck QF1001, QF1003, QF1012, ST1005. Default: each is decided again from its measured findings, not from the old exclusion.
8. `golangci.jsonschema.json`. Default: a reference only, left untracked and not cited in the config. Wiring it into the editor with `# yaml-language-server: $schema=` is the owner's call.
</decisions>

<acceptance>
Paste the output of each item. Do not describe it.
1. `golangci-lint config verify` exits 0.
2. `make lint` exits 0, prints `0 issues`, and prints no `warn-unused` line.
3. Proof of life. Each tier 1 and 2 linter, and each gosec rule the old config hid, that reports nothing on the codebase does fire: a scratch file with one known violation is reported under the final config, then deleted. `git status` shows no scratch file.
4. Every `//nolint` names a linter and carries a reason.
5. `make test-ast` passes after the last code change.
6. `make build` succeeds, and `./bin/grepai config validate`, `search` and `trace callers` answer on the existing index of this repo. Runs of `index` and `watch` go to the owner.
7. `git diff --stat` of the code changes, with the tier of the rule behind each file.
</acceptance>

<self_review>
Check these before you report. Repair what fails.
- Accuracy: every linter name, rule ID and settings key exists in v2.15.0 (catalogue, schema, or `config verify`).
- No silencing: no exclusion without a reason beside it; no tier 1 to 3 rule off; nothing switched off for being noisy.
- Completeness: 115 rows, none empty.
- Evidence: each statement about what a rule does cites the catalogue, the upstream doc, or a run.
- Diff size: the size of the code changes is in the report.
Label whatever you could not verify.
</self_review>

<output_format>
1. Decision table: `linter or rule | tier | autofix | raw findings | decision | what closes the findings | reason`.
2. The final `.golangci.yml`.
3. The acceptance output.
4. Code changes by tier, exclusions by scope, rules left off, open items. Offer a follow-up bean for each open item.

Three rows of the table, as to form (counts come from the raw run):

| linter or rule | tier | autofix | raw findings | decision | what closes the findings | reason |
|---|---|---|---|---|---|---|
| errorlint | 2 | yes | 14 | on | autofix, the rest by hand | misuse of error wrapping; every finding is a code change |
| wsl_v5 | 4 | yes | 828 | on | autofix | blank-line layout; the fixer does the work |
| varnamelen | 4 | no | 498 | off | none | taste about name length against scope, with no fixer |

Wrong: gosec reports 393 times, so `gosec.excludes` gets G104 and G304. Right: read the findings, fix the real defects, exclude the rest by rule and by scope, with the reason.
</output_format>

<constraints>
- git (the owner's global rule, 2026-11-30): the working tree is yours; history, refs, HEAD, the index and the remote belong to the owner. Undo your own change by file path, with `git restore <path>` or `git checkout -- <path>`: never on `.` or a directory, never on a file you did not change. `git clean -f` only on a path you created. No commit, stash, switch, merge, rebase, revert, cherry-pick, `add`, or `reset` without a path. When git answers `Operation not permitted`, stop and report.
- Verified on 2026-11-30 in the owner's sandbox: `git restore -- <file>`, `git checkout -- <file>` and `git clean -f -- <own file>` work.
- One step, one undo. `git restore <path>` brings back the HEAD version, so it also drops earlier uncommitted steps in that file. Where steps overlap, keep each step's `git diff` in a file outside the repo and reverse it with `git apply -R`.
- Dependencies are read-only. Do not install, upgrade or pin golangci-lint, and do not add it to `go.mod`.
- Never run `grepai index` or `grepai watch`.
- CI/CD is out of scope (owner, 2026-11-29). Do not edit `.github/workflows/`; the pipeline will be reworked later. The config still has to be valid for the CI version, v2.15.0.
- Code changes keep configs, indexes, CLI and MCP outputs working (the V1 stability rules in AGENTS.md).
- In the agent sandbox, 17 tests that call `git init` fail with `Operation not permitted`; they pass natively. Report them as sandbox failures and hand `make test-ast` to the owner for a native run.
- AGENTS.md and the owner's global rules apply: grepai and LSP for code search, `no-workarounds`, `make lint` at the end of each cycle.
</constraints>

```

## Work status

Reopened by the owner on 2026-11-29. The steps are those of `<procedure>` in the prompt.

- [ ] Decisions: the owner answers the eight questions or takes the defaults
- [ ] Step 1, inventory: a row for each of the 115 linters (tier, autofix, deprecated, decision, reason)
- [ ] Step 2, measure: raw run grouped by linter; a sample of each linter's findings sorted
- [ ] Step 3, decide: decision table filled; trigger snippets for tier 1 and 2 rules that report nothing
- [ ] Step 4, `.golangci.yml` written, a comment on every non-default decision
- [ ] Step 5, findings closed in code, tier by tier; `make test-ast` after each batch
- [ ] Step 6, acceptance: config verify, make lint, proof of life, nolint directives, tests, diff stat
- [ ] Step 7, report; a follow-up bean offered for each open item
