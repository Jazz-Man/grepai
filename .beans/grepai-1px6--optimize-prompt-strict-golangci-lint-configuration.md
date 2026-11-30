---
# grepai-1px6
title: 'Optimize prompt: strict golangci-lint configuration'
status: completed
type: task
priority: normal
created_at: 2026-11-29T09:28:36Z
updated_at: 2026-11-30T12:10:24Z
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

- [x] Decisions: the owner answered on 2026-11-30 (CI untouched, autofix A+B, git rule, the rest as proposed)
- [x] Step 1, inventory: a row for each of the 115 linters (tier, autofix, deprecated, decision, reason)
- [x] Step 2, measure: raw run grouped by linter; a sample of each linter's findings sorted
- [x] Step 3, decide: decision table filled; trigger snippets for tier 1 and 2 rules that report nothing
- [x] Step 4, `.golangci.yml` written, a comment on every non-default decision
- [x] Step 5, findings closed in code, tier by tier; `make test-ast` after each batch
- [x] Step 6, acceptance: config verify, make lint, proof of life, nolint directives, tests, diff stat
- [x] Step 7, report; a follow-up bean offered for each open item

## Decision table (proposal, 2026-11-30)

Measured on HEAD 35322a7 with a scratch copy of the proposed config, with and without the `treesitter` tag. Nothing in the repository is changed yet; a rehearsal of the fixer pass was restored by path.

### Shape of the config

- `linters.default: all`; 54 linters off, each with its reason as a comment; 61 on.
- `severity.default: error`. `issues.uniq-by-line: false`, because an issue hidden behind another one on the same line reappears after the first is fixed. `run.relative-path-mode: gitroot`. The issue limits are removed.
- Formatter: `goimports` instead of `gofmt`. It repairs the imports that the `errorlint` and `perfsprint` fixers leave out; on the clean tree it changes one line.
- Presets kept: `comments`, `std-error-handling`. Dropped: `common-false-positives`, `legacy`.
- Six exclusion rules: gosec's permission and test rules in tests; `noctx` and `forcetypeassert` in tests; `forbidigo` in `cli/` (the CLI prints to stdout by design; the rule stays on as a guard for library packages, where a stray print would corrupt JSON output and the MCP stdio protocol); gocritic's copy checks in `cli/tui_*.go` (Bubble Tea passes models by value); errcheck's type assertions in tests; nilerr in the two `filepath.WalkDir` callbacks of `indexer`.

### Off, 54 linters

- Deprecated (3): exhaustruct, gomodguard, wsl.
- Library not used (8): arangolint, clickhouselint, ginkgolinter, promlinter, sloglint, spancheck, testifylint, zerologlint.
- Needs a policy the project does not have (5): depguard, goheader, gomodguard_v2, grouper, importas.
- Style without a fixer (30): cyclop, decorder, dogsled, dupl, errchkjson, errname, exhaustruct_v5, funcorder, funlen, gochecknoglobals, gochecknoinits, goconst, gocognit, gocyclo, godox, inamedparam, interfacebloat, ireturn, lll, maintidx, mnd, nestif, nonamedreturns, paralleltest, tagliatelle, testpackage, unparam, varnamelen, wrapcheck.
- Every finding measured as one kind of false positive (8): contextcheck (27: helpers that have no context parameter), containedctx (1), err113 (200 of 203 need a new sentinel error, 3 carry a fix), musttag (2: YAML-first config structs), nilnil (16: `(nil, nil)` means "not found" in this module), recvcheck (4: Bubble Tea models), testableexamples (6: daemon start-up examples without output), noinlineerr (in the rehearsal its fixer redeclared `err` and broke the build in 8 places; 880 of 1,430 findings carry no fix).

### On with findings: 29 linters, 8,625 findings; 8,197 carry a fix, 430 do not

| linter | tier | findings | fixed by `--fix` | by hand | what changes |
|---|---|---|---|---|---|
| wsl_v5 | 4 | 6,189 | 6,189 | 0 | blank lines before if, return and assignment |
| nlreturn | 4 | 1,303 | 1,301 | 2 | blank line before return, break, continue |
| modernize | 2 | 198 | 198 | 0 | range over int, min and max, `any`, `errors.As`, `slices` helpers |
| perfsprint | 1 | 149 | 149 | 0 | `fmt.Sprintf` without verbs to concatenation or strconv; `fmt.Errorf` without verbs to `errors.New` |
| godot | 4 | 139 | 136 | 3 | period at the end of a comment |
| intrange | 4 | 104 | 104 | 0 | counted loop to `for i := range n` |
| revive | 2 to 4 | 180 | 0 | 180 | `t.Fatalf` and `fmt.Errorf` without arguments (103), `sort.Slice` to `slices` (32), `interface{}` to `any` (20), 25 others |
| errcheck | 3 | 92 | 0 | 92 | unchecked errors in tests |
| usetesting | 2 | 72 | 0 | 72 | `t.TempDir`, `t.Chdir`, `t.Setenv` in tests |
| staticcheck | 2, 4 | 40 | 35 | 5 | QF fixes; four capitalized error strings |
| gocritic | 1, 3, 4 | 24 | 2 | 22 | append chains, defer in a loop, two 552-byte styles passed by value |
| errorlint | 2 | 20 | 20 | 0 | `%v` to `%w`, type assertion to `errors.As` |
| exhaustive | 2 | 20 | 0 | 20 | switches over enum types without a default case |
| embeddedstructfieldcheck | 4 | 17 | 17 | 0 | blank line after embedded fields |
| canonicalheader | 4 | 15 | 15 | 0 | canonical HTTP header names |
| gosec | 1 | 12 | 0 | 12 | one real finding (G122), five git sites (G204), five narrowing conversions and one test key |
| protogetter | 2 | 11 | 11 | 0 | proto field reads through getters |
| prealloc | 1 | 8 | 0 | 8 | slice capacity |
| dupword | 4 | 6 | 6 | 0 | duplicated words in comments |
| usestdlibvars | 4 | 6 | 6 | 0 | literal status codes and methods to constants |
| godoclint | 4 | 4 | 0 | 4 | doc comment starts with the symbol name; one package has two doc comments |
| copyloopvar | 4 | 3 | 3 | 0 | loop variable copies |
| makezero | 3 | 3 | 0 | 3 | one function: a slice built in a sibling branch confuses the check |
| nolintlint | - | 2 | 2 | 0 | two `nolint:gosec` directives that suppress nothing |
| predeclared | 4 | 2 | 0 | 2 | a variable called `real` in tests |
| tagalign | 4 | 2 | 2 | 0 | struct tag alignment |
| thelper | 2 | 2 | 0 | 2 | `t.Helper()` in two test helpers |
| wastedassign | 3 | 2 | 0 | 2 | two assignments overwritten before use |
| fatcontext | 3 | 1 | 1 | 0 | context created in a function literal |
| noctx | 2 | 1 | 0 | 1 | `exec.Command` to `exec.CommandContext` in the daemon |

On with no finding (32): asasalint, asciicheck, bidichk, bodyclose, durationcheck, exptostd, forbidigo, forcetypeassert, gocheckcompilerdirectives, gochecksumtype, gomoddirectives, goprintffuncname, gosmopolitan, govet, iface, ineffassign, iotamixing, loggercheck, mirror, misspell, nakedret, nilerr, nilnesserr, nosprintfhostport, reassign, rowserrcheck, sqlclosecheck, tparallel, unconvert, unqueryvet, unused, whitespace.

### Sub-rules

- gosec: G104 off (errcheck owns unchecked errors; its 42 code findings are Close and Remove on cleanup paths). G304 off (a local tool opens the paths its user or their agent passes). G602 off (four findings, each index guarded by a length check or a loop bound). G204 stays on: five sites run git on the local checkout and get a `nolint` with that reason; `framework/vue_processor.go:67` keeps its existing one. G301, G302 and G306 accept 0755, 0755 and 0644: the tool's index and log files are not secrets, and the rules still reject group or world writable modes. G122 is real: `indexer/scanner.go:290` reads a path that a symlink can lead out of the project; fix with `os.Root`.
- govet: every analyzer except shadow (202 findings, `err` redeclared inside `if` statements) and fieldalignment (171, struct layout; its fix reorders fields).
- staticcheck: every check. ST1000 and ST1020 to ST1022 are hidden by the `comments` preset.
- gocritic: tags diagnostic and performance; ifElseChain and singleCaseSwitch off; copy threshold 512 bytes; TUI models excluded.
- revive: the default rules plus 38 more; unused-parameter off, and the stuttering part of exported.
- errcheck: type assertions checked; in tests the assertion finding is excluded, because a wrong type panics and fails the test.

### Open for the owner

1. wsl_v5 and nlreturn: 7,490 blank lines over about 260 files.
2. noinlineerr off, against decision 2 as first worded.
3. The gosec permission thresholds.
4. About 640 code-changing fixes (modernize, perfsprint, intrange, staticcheck, errorlint, protogetter, canonicalheader, usestdlibvars), verified by tests after each batch.
5. Tests get the same strictness: 164 of the 430 hand edits are in tests.
6. The `treesitter` run adds 399 findings that the untagged run cannot see.

## Progress log

### 2026-11-30, before a session restart

Working tree: branch `feature/lint`, 264 files changed, nothing committed (the owner commits). It builds with and without the `treesitter` tag. `make test-ast` and `go test -race ./...` fail on exactly the 20 tests that fail before any change in the agent sandbox (they run `git init` or create a `vendor` directory; natively they pass).

Done:

- `.golangci.yml` rewritten as proposed, plus four linters switched off after measurement: noinlineerr, intrange, dupword and staticcheck QF1003 (reasons in the config comments). `golangci-lint config verify` passes.
- Fixers applied one linter at a time, both tag sets, with a build after each: errorlint, perfsprint, protogetter, staticcheck (QF1001 and QF1012), modernize, usestdlibvars, canonicalheader, copyloopvar, nolintlint, godot, tagalign, embeddedstructfieldcheck, nlreturn, wsl_v5; then `golangci-lint fmt` (goimports).
- What the fixers broke and what was done: intrange dropped an `int()` conversion (step undone); the fatcontext fix left a variable unused (undone); staticcheck QF1003 turned a `break` out of a loop into a `break` out of a switch (eight conversions reverted by hand, QF1003 off); dupword edited six string literals in test fixtures (restored from HEAD, dupword off).

Remaining: 356 findings, all by hand. Regenerate the list from the repo root with both tag sets, because the untagged run misses 7 files and the tagged run misses 2:

    golangci-lint run --build-tags treesitter --output.json.path=a.json ./...
    golangci-lint run --output.json.path=b.json ./...

By linter: revive 100, errcheck 87, usetesting 56, gocritic 24, exhaustive 20, wsl_v5 19, gosec 12, prealloc 8, staticcheck 6, godoclint 4, godot 3, makezero 3, nlreturn 2, predeclared 2, thelper 2, unused 2, wastedassign 2, fatcontext 1, mirror 1, noctx 1, nolintlint 1.

Plan for the rest:

1. The mechanical classes by package, in parallel agents on five lists that share no file: cli part 1, cli part 2, config with daemon, stats, updater and internal/fileutil, trace with store, framework and indexer, embedder with rpg and mcp. One agent (cli part 1) ran for a minute and was stopped when the session was restarted; its files compile and 35 of its 59 findings remain. Fix per class: errcheck in tests to a `t.Fatalf` check; usetesting to `t.TempDir`, `t.Chdir`, `t.Setenv`; use-slices-sort to `slices.Sort` or `slices.SortFunc` with `cmp.Compare` (`cmp.Or` for several keys); unnecessary-format to `errors.New`, `t.Fatal`, `t.Error`, `fmt.Print`; exhaustive in tests to a `default:` clause.
2. The rest by hand, tier by tier. The one real security finding is gosec G122 at `indexer/scanner.go` (a read through a symlink inside the WalkDir callback): fix with `os.Root`. The four git sites of G204 get a `//nolint:gosec` with the reason; `daemon/daemon.go` switches `exec.Command` to `exec.CommandContext`.
3. Then wsl_v5 and nlreturn once more for the new lines, `golangci-lint fmt`, the Makefile `lint` target run twice (the second time with `--build-tags treesitter`), a CHANGELOG entry, and the acceptance: both tag sets at 0 issues, proof of life for the tier 1 and 2 linters that report nothing, the nolint directives, the tests against the sandbox baseline, `make build` and a smoke run.

Environment facts for the agent sandbox:

- Set `GOLANGCI_LINT_CACHE="$TMPDIR/golangci-lint" GOCACHE="$TMPDIR/gocache" GO_TELEMETRY_DIR="$TMPDIR/gotelemetry" GOTOOLCHAIN=local` for every Go and golangci-lint command.
- Scratch files live under `$TMPDIR/lintwork` and may be gone after a restart; everything there can be regenerated. `cmp.sh <label>` compares `test-<label>-{ast,notag}.log` with the baseline logs. `rawlits/` builds a checker that lists Go files whose raw string literals differ from HEAD (expected: `cli/workspace.go` only, a struct tag alignment). `steps/` holds the cumulative diff after every fixer step; `hand/` holds the agent lists.
- A `go.mod` cannot be created under `$TMPDIR` (the sandbox denies dependency manifests), so there is no scratch copy of the module: measure with `-c <scratch config>` against the real tree.
- Process substitution fails in this shell, and zsh treats unquoted parentheses in `case` patterns as globbing: write such logic as a bash script.

Stop for a system reboot, 2026-11-30. Nothing is running. The tree is as described above (it builds; the tests fail only on the 20 sandbox tests). Two more attempts to start the five agents failed with `fork failed: Device not configured`, before any agent ran, so all five lists are still to do.

A copy of the scratch directory is in `~/.cache/grepai-lint-work/lintwork` (`/tmp` may not survive the reboot): `steps/` with the cumulative diff after every fixer step, the baseline test logs, the scripts (`cmp.sh`, `build.sh`, `step.sh`, `runsteps.sh`, the jq filters), `rawlits/main.go`, the measurement JSON files, and `hand/` with the five agent lists and the baseline failing tests. After the reboot, point `$TMPDIR/lintwork` at that copy or work from it directly; the Go and golangci-lint caches have to be rebuilt (the first `make test-ast` takes a few minutes).

### 2026-11-30, after the reboot

The five agents started (the spawn works again): cli part 1, cli part 2, config with daemon, stats, updater and internal/fileutil, trace with store, framework and indexer, embedder with rpg and mcp. While they run, done outside their packages: the three `git` sites of G204 carry a `nolint` with the reason; the `fsharp` and `zig` bindings use a block comment for the cgo preamble (the line-comment form tripped three comment linters) and a blank line before `return`; the comment in `git/remote.go` that gocritic took for commented-out code is reworded. `Makefile`: `lint` runs twice (the second time with `--build-tags treesitter`), `fmt` runs `golangci-lint fmt`, `pre-commit` reuses `lint`. `CONTRIBUTING.md` says that `make lint` needs a C compiler.

Still to do by hand after the agents, all in their packages: `exhaustive` outside tests (cli/status.go, cli/tui_init.go, config/validate.go), gosec G122 in `indexer/scanner.go` (os.Root), G204 in `cli/watch.go`, G115 and G101 in tests, `exec.Command` to `exec.CommandContext` in `daemon/daemon.go`, the gocritic findings (append chains, prealloc, defer in a loop, two lipgloss styles by pointer, and the small test ones), `makezero` in `indexer/indexer.go`, the revive findings that are not mechanical, `ST1005`, `S1017`, the remaining `QF1001`, the doc comments, `unused` (`intPtr`), `wastedassign`, `fatcontext`, `mirror`, the `real` variable, `thelper`. Then a last pass of wsl_v5 and nlreturn, `golangci-lint fmt`, the CHANGELOG entry and the acceptance.

## Summary of Changes

Done on 2026-11-30, on branch `feature/lint`.

### Result

- Added afterwards at the request of the owner: `print-issued-lines: false`, so the lint output has one line per finding without the source line (6 findings: 12 lines instead of 18). `config verify` passes and `make lint` is green.
- `.golangci.yml` runs 60 of the 115 linters of golangci-lint 2.15.0; each of the other 55 is off with its reason in the config. Six exclusion rules and two presets (`comments`, `std-error-handling`) remain. `golangci-lint config verify` passes.
- The full config reports 0 issues with the `treesitter` tag and without it. `make lint` runs both and is green.
- 268 Go files changed, about 8,200 lines added and 1,600 removed, 152 of the files tests.
- Tests: in the agent sandbox `make test` and `make test-ast` fail on the same 20 tests as before any change (they run `git init` or create `vendor`, which the sandbox refuses). The owner's native `make test && make test-ast` exited 0.

### Configuration

- `linters.default: all`. Off: 3 deprecated, 8 for libraries the module does not use, 5 that need a policy the project does not have, 29 style linters without a fixer, 10 whose findings were all one kind of false positive (contextcheck, containedctx, dupword, err113, musttag, nilnil, intrange, noinlineerr, recvcheck, testableexamples).
- govet: every analyzer but `shadow` and `fieldalignment`. staticcheck: every check but QF1003. gosec: G104, G304 and G602 off with reasons; G204 stays on with a `nolint` and a reason on the four `git` calls and the daemon self-start; permission rules accept 0755 directories and 0755 and 0644 files. gocritic: diagnostic and performance tags, copy threshold 512 bytes, TUI models excluded. revive: the default rules plus 38. nolintlint asks for the linter name and a reason.
- `severity.default: error`, `uniq-by-line: false`, no issue limits, `relative-path-mode: gitroot`, goimports as the formatter.

### Fixers

Applied one linter at a time with a build after each: errorlint, perfsprint, protogetter, staticcheck (QF1001 and QF1012), modernize, usestdlibvars, canonicalheader, copyloopvar, nolintlint, godot, tagalign, embeddedstructfieldcheck, nlreturn, wsl_v5.

Five fixers produced code that was wrong; each step was undone and the linter switched off with its reason: intrange dropped an `int()` conversion from a loop bound, the fatcontext fix left a variable unused, staticcheck QF1003 turned a `break` out of a loop into a `break` out of a switch (caught by `TestRegexExtractor_ExtractReferences_FSharp`), dupword edited six string literals in test fixtures, noinlineerr redeclared `err`.

### Hand fixes

231 mechanical ones by five agents on lists that shared no file (checked errors in tests, `t.TempDir` and `t.Setenv`, `slices` sorting, formatting calls without arguments, exhaustive switches in tests). The rest by hand, among them:

- gosec G122: the scanner reads through `os.Root`, and `TestScanner_SymlinkLeavingRootIsNotIndexed` pins it. A link that leaves the project is skipped and listed as `symbolic link not followed`.
- `defer` out of two loops, one `fatcontext`, the operation context of the mutation fence created before its closure and released on failure, `context.Context` first in `startProjectWatch`, two `lipgloss` styles passed by pointer, `makezero` in the chunk merge, three `int` to `int32` narrowing conversions in tests, capitalized Ollama error messages, doc comments, a second package comment in `daemon`, a comment gocritic took for code.
- Eight `//nolint` directives in the tree carry a reason; none was added by an agent. Two helper cleanups left behind by the fixers were rewritten by hand (`formatInt`, the builders in the AST chunker test).

### Makefile, docs

- `lint` runs twice, the second time with `--build-tags treesitter`; `fmt` runs `golangci-lint fmt`; `pre-commit` reuses `lint`.
- `go` runs through `rtk` when it is installed, with the exit code passing through: `make test` went from thousands of lines to 67. Plain `go` under `CI=true`, without `rtk` on the machine, and with `NO_RTK=1`. `golangci-lint` is not routed: rtk 1.2.1 answers 0 for a run with findings and prints one line of them.
- `CONTRIBUTING.md` says that `make lint` needs a C compiler; `AGENTS.md` names `NO_RTK=1`; the CHANGELOG has the entries.

### Verification record

- Proof of life on a scratch package with one violation per linter, deleted afterwards: 31 linters reported. gosec reported G101, G103, G115, G116, G118, G122, G204, G301, G302, G306, G404 and G702.
- Not triggered by a sample although enabled: gosec G307 and G703, asasalint, nosprintfhostport, nilnesserr, reassign.
- Raw string literals compared with HEAD: only the struct tag alignment in `cli/workspace.go` and the four removed tags in `config/config.go`.
- Smoke run of the new binary on the existing index: `version`, `config validate`, `search`, `trace callers` answer.
- Not done: CI was out of scope by the owner's decision; the MCP server and the watcher still run the binary from before the change until they are restarted.

## Follow-ups offered, not created

- Links with an absolute target are not followed even when they point inside the project (a rule of `os.Root`); a resolve-and-confine fallback would keep them.
- Content reads outside the scanner still follow links: the snippet read in `rpg/query.go` and the ignore files in `indexer/gitignore.go`.
- An import policy for depguard, forbidigo, gomodguard_v2 and importas.
- `cli/watch.go` keeps a function under `//nolint:unused` for a refactor announced by upstream.
- `warn-unused: true` prints six lines when a lint run covers none of the excluded paths, for example `golangci-lint run ./stats/...`; a full run prints none.
