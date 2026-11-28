---
title: Repository Planning Graph
description: Enable and query grepai's Repository Planning Graph (RPG), a feature-level graph of files, symbols and chunks, from the CLI or MCP.
---

The Repository Planning Graph (RPG) groups your code into a feature hierarchy (areas, categories, subcategories) and links it to files, symbols, vector chunks and call dependencies. Use it when search finds relevant code and you also want to know which feature it belongs to and what sits around it.

## Prerequisites

RPG is disabled by default. Enable it in `.grepai/config.yaml` (the `grepai init --ui` wizard also offers it):

```yaml
rpg:
  enabled: true
```

Then build the index:

```bash
grepai index     # one-time build, then exit
# or
grepai watch     # same initial build, then keeps the graph up to date
```

The graph is stored in `.grepai/rpg.gob`. It is built from the symbol index used by [`grepai trace`](/grepai/trace/) and from the vector chunks, so it covers the languages listed in `trace.enabled_languages`.

Quick check:

```bash
grepai rpg search "command line search flow"
```

If RPG is disabled or the graph is empty, the command fails with `RPG is not enabled or index is empty`. If the graph was written by an incompatible version, it fails with `RPG index is outdated; run 'grepai watch' to rebuild` (`grepai index` rebuilds it too).

## Search RPG Nodes

`grepai rpg search` finds nodes whose feature labels or symbol names share words with your query. Scoring is word overlap (Jaccard), not embeddings, so use words that appear in feature or symbol names.

```bash
grepai rpg search "command line search flow"
grepai rpg search "command line search flow" --kinds symbol,file --scope cli --limit 5
grepai rpg search "command line search flow" --json
```

| Flag | Description | Default |
|------|-------------|---------|
| `--kinds` | Comma-separated node kinds: `area`, `category`, `subcategory`, `file`, `symbol`, `chunk` | `symbol` |
| `--scope` | Keep only nodes whose feature path starts with this prefix, such as `cli` or `rpg/query` | none |
| `--limit`, `-n` | Maximum number of results | `10` |
| `--json` | JSON output | |
| `--toon`, `-t` | Token-efficient TOON output | |

Each result shows the node name, kind, score, node ID, feature path and file location. Pass the node ID to `fetch` or `explore`.

Node IDs follow this format:

| Kind | ID format | Example |
|------|-----------|---------|
| Symbol | `sym:<path>:<name>` or `sym:<path>:<Receiver>.<name>` | `sym:cli/search.go:runSearch` |
| File | `file:<path>` | `file:cli/search.go` |
| Area | `area:<name>` | |
| Category | `cat:<area>/<name>` | |
| Subcategory | `subcat:<parent>/<name>` | |
| Chunk | `chunk:<chunk-id>` | |

## Fetch Node Context

`fetch` shows one node with its hierarchy and edges:

```bash
grepai rpg fetch "sym:cli/search.go:runSearch"
grepai rpg fetch "sym:cli/search.go:runSearch" --json
```

The text output lists the node ID, kind, symbol, feature, feature path, file and line, then the number of parents, children, incoming edges and outgoing edges, followed by a code preview when one is available. Use `--json` or `--toon` to get the full parent, child and edge lists.

## Explore Neighborhoods

`explore` walks the graph breadth-first from a starting node:

```bash
grepai rpg explore "sym:cli/search.go:runSearch"
grepai rpg explore "sym:cli/search.go:runSearch" --direction forward --depth 1 --edge-types invokes --json
```

| Flag | Description | Default |
|------|-------------|---------|
| `--direction` | `forward` (outgoing edges), `reverse` (incoming edges) or `both` | `both` |
| `--depth`, `-d` | Maximum traversal depth | `2` |
| `--edge-types` | Comma-separated edge types to follow (see below) | all |
| `--limit`, `-n` | Maximum number of nodes returned | `100` |
| `--json` | JSON output | |
| `--toon`, `-t` | Token-efficient TOON output | |

Edge types:

| Edge type | Meaning |
|-----------|---------|
| `feature_parent` | Hierarchy node to child node (area, category, subcategory, file) |
| `contains` | File to the symbols it defines |
| `invokes` | Symbol calls symbol |
| `imports` | File imports file or package |
| `maps_to_chunk` | Symbol to the vector chunk that holds its code |
| `semantic_sim` | Symbols with similar features or call patterns |

## Configuration

RPG is configured in the `rpg` section of `.grepai/config.yaml`. The reference for every key, with defaults and valid values, is in [RPG Options](/grepai/configuration/#rpg-options).

Three keys decide what the graph looks like:

- `rpg.feature_mode` sets how feature labels are made. `local` derives verb-object labels (such as `validate token`) from symbol names with heuristics. `llm` and `hybrid` ask a chat model instead. A heuristic label can carry keyword noise, for example a file whose feature reads like `operate if`. Treat feature paths as a way to navigate, not as documentation of the code.
- `rpg.drift_threshold` sets how much the features of an edited file must change before it moves to another place in the hierarchy.
- `rpg.feature_group_strategy` sets how groups of more than 100 similar symbols are cut down when `semantic_sim` edges are built.

When RPG is enabled, `grepai trace` and `grepai search` results also show the feature path of each symbol or chunk.

### RPG and the watcher

With `grepai watch`, the graph follows an edit in two steps. The nodes of the edited file and its place in the hierarchy are updated as soon as the file is indexed. Its call, import and similarity edges are rebuilt later by a background worker, and the graph is saved to `rpg.gob` after that.

Four keys set the timing. They live under `watch`, are listed in [Watcher Options](/grepai/configuration/#watcher-options), and only take effect when `rpg.enabled` is `true`:

| Key | Sets |
|-----|------|
| `watch.rpg_derived_debounce_ms` | how often the worker looks for files whose edges need a rebuild |
| `watch.rpg_persist_interval_ms` | how often the graph is saved when it has unsaved changes |
| `watch.rpg_full_reconcile_interval_sec` | how often all call, import and similarity edges are rebuilt, whether or not code changed |
| `watch.rpg_max_dirty_files_per_batch` | how many changed files are handled in one pass; when more pile up, the next pass is a full rebuild |

The edges of a just-edited file are rebuilt at the worker's next pass, up to `rpg_derived_debounce_ms` later.

## MCP Parity

MCP clients get the same features as these tools:

- `grepai_rpg_search` (`query`, `scope`, `kinds`, `limit`)
- `grepai_rpg_fetch` (`node_id`)
- `grepai_rpg_explore` (`start_node_id`, `direction`, `depth`, `edge_types`, `limit`)

Defaults match the CLI. The CLI uses positional arguments and `--json`/`--toon`; MCP tools take named parameters and a `format` parameter (`json` by default, or `toon`). See [MCP Integration](/grepai/mcp/).
