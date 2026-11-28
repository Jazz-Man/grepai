---
title: Configuration
description: Reference for every option in .grepai/config.yaml - embedder, store, chunking, framework processing, watcher, search, trace, RPG and ignore rules - with defaults, valid values and what happens when a key is omitted.
---

This page documents `.grepai/config.yaml`, the per-project configuration file. It is the reference for every key: what each one does, its default, and what happens when you leave it out. The guides explain how to use the options for a task and link back here:

| Topic | Guide |
|-------|-------|
| Embedding providers | [Embedders](/grepai/backends/embedders/) |
| Vector stores | [Vector Stores](/grepai/backends/stores/) |
| Search ranking | [Semantic Search](/grepai/search-guide/), [Search Boost](/grepai/search-boost/), [Hybrid Search](/grepai/hybrid-search/) |
| Call graphs and property refs | [Call Graph Analysis](/grepai/trace/) |
| Repository Planning Graph | [Repository Planning Graph](/grepai/rpg/) |
| The watcher | [File Watching](/grepai/watch-guide/) |
| Worktrees and workspaces | [Git Worktrees](/grepai/git-worktrees/), [Workspace Management](/grepai/workspace/) |

## Config File Location

grepai stores its configuration in `.grepai/config.yaml` at your project root. `grepai init` creates it with defaults. Commands look for `.grepai/` in the current directory and then in each parent directory, so you can run them from any subfolder.

The most common change is switching the embedder. For example, to use OpenAI instead of Ollama:

```yaml
embedder:
  provider: openai
  model: text-embedding-3-small
  endpoint: https://api.openai.com/v1
```

```bash
export OPENAI_API_KEY="sk-..."
grepai index
```

> **Note:** Changing the embedder model or dimensions makes existing vectors incompatible. Delete the index (`rm .grepai/index.gob` for the GOB store) and re-index. The same applies to chunking changes: files already indexed are not re-chunked until they change.

Multi-project workspaces use a separate file, `~/.grepai/workspace.yaml`. See [Workspace Management](/grepai/workspace/).

### Files in `.grepai/`

| File | Written by | Contents |
|------|------------|----------|
| `config.yaml` | `grepai init`, later rewritten by `grepai watch` and `grepai index` | This configuration. |
| `index.gob` | indexing, with the `gob` store | Vector index. |
| `symbols.gob` | indexing | Symbol index used by `grepai trace`, `grepai refs` and the RPG. |
| `rpg.gob` | indexing, when `rpg.enabled` is `true` | The Repository Planning Graph. |
| `index-meta.json` | indexing | The embedder an index was built with. A mismatch with the config makes `grepai index` and `grepai watch` rebuild the index, and `grepai search` refuse the stale one. |
| `stats.json` | `grepai search` and `grepai trace` | Token savings shown by `grepai stats`. |
| `writer.lock` | `grepai watch`, `grepai index` | Lock that admits one writer per project. |

## How Loading Works

Every command except `grepai init` loads the nearest `.grepai/config.yaml`, fills in the defaults and validates the result. A file with a problem stops the command. All problems are listed at once, each with the key it belongs to.

1. **Fills defaults.** A missing or zero value takes the default shown in the tables below. Four things are not filled and stay as written: `embedder.provider`, `embedder.model`, `store.backend` and the `ignore` list. The whole `search` section has no load-time defaults: without it, boost, hybrid search and deduplication are all off.
2. **Validates.** These stop the command:
   - **An option that does not exist**, at any depth, including inside a `search.boost` rule. It is either misspelled or was written by a newer grepai version that this binary does not know yet. Such a key used to be ignored, and was dropped the next time the file was saved.
   - **A value of the wrong type**, for example `chunking.size: abc`.
   - **A name outside the ones the key accepts**: `embedder.provider`, `store.backend`, `chunking.strategy` and `framework_processing.mode`. An empty value counts as not set.
   - **A number out of range**: the minimums of the four `watch.rpg_*` keys, and the `rpg` ranges when `rpg.enabled` is `true`.
   - **An entry that would be ignored**: a `chunking.custom_extensions` entry without a leading dot, or a `trace.enabled_languages` entry that is not a lowercase extension with a leading dot.

Not checked: whether the embedder endpoint answers, whether an API key or a DSN is present, and whether `external_gitignore` points to a file. grepai reports those when it uses them.

`grepai config validate` runs these checks and nothing else. The MCP tools report the same list as a tool error. See [Command Line Interface](/grepai/cli/#grepai-config) and [MCP Integration](/grepai/mcp/#troubleshooting).

Two keys fail at startup when they are empty, because nothing fills them: `embedder.provider` (`unknown embedding provider`) and `store.backend` (`unknown storage backend`).

## Full Configuration Reference

This is the file that `grepai init --yes` generates, shortened and annotated. Keys you omit fall back to defaults when the file is loaded, except where noted.

```yaml
version: 1

embedder:
  provider: ollama              # ollama | lmstudio | openai | openrouter | synthetic | requesty
  model: nomic-embed-text
  endpoint: http://localhost:11434
  dimensions: 768               # vector size; see "Embedder Options"
  # api_key: ""                 # cloud providers; prefer an environment variable
  # parallelism: 4              # concurrent requests (openai only), default 4
  # request_timeout_seconds: 60 # HTTP timeout per request; default 60 (90 for synthetic), ignored by requesty
  # max_retries: 5              # retries on HTTP 429/5xx (openai only)
  # max_batch_size: 2000        # inputs per request (openai only)
  # max_batch_tokens: 280000    # estimated tokens per request (openai only)

store:
  backend: gob                  # gob | postgres | qdrant
  # postgres:
  #   dsn: postgres://user:pass@localhost:5432/grepai
  # qdrant:
  #   endpoint: localhost
  #   port: 6334
  #   use_tls: false
  #   collection: ""            # default: derived from the project path
  #   api_key: ""               # for Qdrant Cloud

chunking:
  size: 512                     # chunk budget in tokens (estimated as 4 characters per token)
  overlap: 50                   # tokens shared by neighboring chunks
  strategy: fixed               # fixed | ast (experimental)
  # custom_extensions:          # extra file extensions to index
  #   - .tengo
  #   - .prisma
  # max_file_size_bytes: 5242880  # file size cap in bytes (default: 1 MB)

framework_processing:           # pre-processing of framework single-file components
  enabled: true
  mode: auto                    # auto | require | off
  node_path: node               # command in PATH or absolute path outside the project
  frameworks:
    vue:
      enabled: true
    svelte:
      enabled: false
    astro:
      enabled: false
    solid:
      enabled: false

watch:
  debounce_ms: 500              # wait time before processing a burst of file events
  # discover_worktrees: true    # also watch linked git worktrees (read from the main worktree only)
  # last_index_time: ...        # written by grepai watch/index, do not edit
  rpg_persist_interval_ms: 1000 # RPG settings, see "Watcher Options"
  rpg_derived_debounce_ms: 300
  rpg_full_reconcile_interval_sec: 300
  rpg_max_dirty_files_per_batch: 128

search:
  boost:
    enabled: true
    penalties:                  # 17 default rules (tests, mocks, fixtures, generated code, docs)
      - pattern: _test.
        factor: 0.5
    bonuses:                    # 3 default rules (/src/, /lib/, /app/)
      - pattern: /src/
        factor: 1.1
  hybrid:
    enabled: false
    k: 60
  dedup:
    enabled: true               # keep only the best chunk per file

trace:
  enabled_languages:            # extensions included in the symbol index
    - .go
    - .js
    - .ts
    # ... .jsx .tsx .vue .py .php .lua .gd .rb .c .h .cpp .hpp .cc .cxx .hxx
    #     .rs .zig .cs .java .fs .fsx .fsi .pas .dpr

rpg:                            # Repository Planning Graph, see "RPG Options"
  enabled: false
  feature_mode: local
  drift_threshold: 0.35
  max_traversal_depth: 3
  llm_provider: ollama
  llm_endpoint: http://localhost:11434/v1
  llm_timeout_ms: 8000
  feature_group_strategy: sample

ignore:                         # directory or file names skipped everywhere
  - .git
  - .grepai
  - node_modules
  - vendor
  - bin
  - dist
  - __pycache__
  - .venv
  - venv
  - .idea
  - .vscode
  - target
  - .zig-cache
  - zig-out
  - qdrant_storage

# external_gitignore: "~/.config/git/ignore"
```

Notes on specific keys:

- `version` is the format version of the file. Only `1` exists.
- `ignore` replaces the default list when you set it. Copy the defaults if you want to keep them.
- `search` has no load-time defaults. If your config has no `search:` section (for example, an older file), boost and deduplication are off. Run `grepai init` in a scratch directory to get the current defaults.
- Older config files may still contain `trace.mode`, `trace.exclude_patterns`, `update.check_on_startup` or `rpg.store_path`. These keys never had any effect and were removed; grepai ignores them and drops them the next time it saves the file.

## Embedder Options

The embedder turns code chunks and queries into vectors.

| Key | Default | If omitted or `0` | What it does |
|-----|---------|-------------------|--------------|
| `provider` | `ollama` | not filled; an empty value fails at startup | One of `ollama`, `lmstudio`, `openai`, `openrouter`, `synthetic`, `requesty`. An unknown name fails at startup. |
| `model` | the provider's default model (table below) | not filled | Model name sent to the provider. |
| `endpoint` | the provider's default endpoint | filled with the provider's default endpoint | Base URL of the provider's API. |
| `api_key` | empty | empty | Key for the cloud providers. When empty, grepai reads the provider's environment variable, and only for the official endpoint (see [Environment Variables](#environment-variables)). A key set here is stored in plain text and takes precedence over the environment. |
| `dimensions` | `768` for `ollama`, `lmstudio`, `synthetic`; unset for the others | `768` for `ollama`, `lmstudio`, `synthetic`; unset for the others | Vector size. It must match what the model returns. It is part of the embedder identity recorded in `index-meta.json`, so changing it rebuilds the index. |
| `parallelism` | `4` | `4` | Number of concurrent requests. Read by the `openai` provider only; the other providers ignore it. Lowered automatically after rate-limit responses and raised again after a run of successful requests. |
| `request_timeout_seconds` | `60` | provider default: 60 s, or 90 s for `synthetic` | HTTP timeout for one embedding request. Read by every provider except `requesty`. Raise it for a slow self-hosted endpoint. |
| `max_retries` | `5` | `5` | Retry attempts for HTTP 429 and 5xx responses. `openai` only. |
| `max_batch_size` | `2000` | `2000` | Maximum inputs sent in one request. `openai` only. |
| `max_batch_tokens` | `280000` | `280000` | Maximum estimated tokens sent in one request. `openai` only. |

If you do not set `endpoint`, grepai uses the provider's default. `dimensions` must match the vector size of your model:

| Provider | Default model | Default endpoint | Default `dimensions` | API key environment variable |
|----------|---------------|------------------|----------------------|------------------------------|
| `ollama` | `nomic-embed-text` | `http://localhost:11434` | 768 | none |
| `lmstudio` | `text-embedding-nomic-embed-text-v1.5` | `http://127.0.0.1:1234` | 768 | none |
| `openai` | `text-embedding-3-small` | `https://api.openai.com/v1` | model's native size | `OPENAI_API_KEY` |
| `openrouter` | `openai/text-embedding-3-small` | `https://openrouter.ai/api/v1` | model's native size | `OPENROUTER_API_KEY`, then `OPENAI_API_KEY` |
| `synthetic` | `hf:nomic-ai/nomic-embed-text-v1.5` | `https://api.synthetic.new/openai/v1` | 768 | `SYNTHETIC_API_KEY`, then `OPENAI_API_KEY` |
| `requesty` | `openai/text-embedding-3-small` | `https://router.requesty.ai/v1` | model's native size | `REQUESTY_API_KEY`, then `OPENAI_API_KEY` |

For `openai`, `openrouter` and `requesty`, leave `dimensions` unset to use the model's native size: 1536 for `text-embedding-3-small`, 3072 for `text-embedding-3-large`, 4096 for `qwen/qwen3-embedding-8b`. For local providers, set `dimensions` yourself when you use a model other than the default.

See [Embedders](/grepai/backends/embedders/) for setup details for each provider.

### Ollama (Local - Recommended)

```yaml
embedder:
  provider: ollama
  model: nomic-embed-text
  endpoint: http://localhost:11434
  dimensions: 768
```

Pull the model first with `ollama pull nomic-embed-text`. To use another model, pull it and set `model` and `dimensions` to match. Common choices:

| Model | Dimensions | Notes |
|-------|-----------|-------|
| `nomic-embed-text` | 768 | Default, English |
| `nomic-embed-text-v2-moe` | 768 | Multilingual |
| `bge-m3` | 1024 | Multilingual |
| `mxbai-embed-large` | 1024 | Larger, slower |
| `all-minilm` | 384 | Small and fast |

For example, for a codebase with comments in several languages:

```yaml
embedder:
  provider: ollama
  model: nomic-embed-text-v2-moe
  endpoint: http://localhost:11434
  dimensions: 768
```

### LM Studio (Local)

Start the LM Studio local server and load an embedding model, then:

```yaml
embedder:
  provider: lmstudio
  model: text-embedding-nomic-embed-text-v1.5
  endpoint: http://127.0.0.1:1234
  dimensions: 768
```

Set `model` to the identifier LM Studio shows for the loaded model, and `dimensions` to its vector size.

### OpenAI (Cloud)

```yaml
embedder:
  provider: openai
  model: text-embedding-3-small   # or text-embedding-3-large
  endpoint: https://api.openai.com/v1
  parallelism: 4                  # concurrent requests, lowered automatically on rate limits
```

Set your key in the environment with `export OPENAI_API_KEY="sk-..."`. You can also put the key in `api_key`, but then it is stored in plain text in `config.yaml`.

### Azure OpenAI / Microsoft Foundry

The `openai` provider works with any endpoint that implements the OpenAI embeddings API. grepai sends `POST <endpoint>/embeddings` with an `Authorization: Bearer <api_key>` header.

```yaml
embedder:
  provider: openai
  model: text-embedding-ada-002     # your deployment's model name
  endpoint: https://YOUR-RESOURCE.openai.azure.com/v1
  dimensions: 1536
```

Provide the key with `api_key`. `OPENAI_API_KEY` is only sent to the official `api.openai.com` endpoint, never to a custom one.

## Storage Options

The store keeps the vectors and runs similarity search.

| Key | Default | If omitted or `0` | What it does |
|-----|---------|-------------------|--------------|
| `backend` | `gob` | not filled; an empty value fails at startup | One of `gob`, `postgres`, `qdrant`. Workspaces accept `postgres` and `qdrant` only. |
| `postgres.dsn` | `postgres://localhost:5432/grepai` | not filled | PostgreSQL connection string. There is no environment variable for it. |
| `qdrant.endpoint` | `localhost` | not filled | Qdrant host or base URL. |
| `qdrant.port` | `6334` | `6334` | gRPC port. |
| `qdrant.collection` | empty | derived from the project path | Collection name. |
| `qdrant.api_key` | empty | empty | API key for Qdrant Cloud. |
| `qdrant.use_tls` | `false` | `false` | TLS for the gRPC connection. |

### GOB (File-based - Default)

```yaml
store:
  backend: gob
```

The index is a single file, `.grepai/index.gob`, next to the symbol index `.grepai/symbols.gob`. No server is needed. This is the right choice for most single-developer projects.

### PostgreSQL with pgvector

```yaml
store:
  backend: postgres
  postgres:
    dsn: postgres://user:pass@localhost:5432/grepai
```

On startup, grepai runs `CREATE EXTENSION IF NOT EXISTS vector` and creates its tables. The database user needs permission to do this, or an administrator must create the `vector` extension first. A shared database lets several projects or worktrees use one index.

> **Note:** `grepai init -b postgres --yes` writes the default DSN `postgres://localhost:5432/grepai`. Change `store.postgres.dsn` if your database uses another host, user or name.

### Qdrant

```yaml
store:
  backend: qdrant
  qdrant:
    endpoint: localhost
    port: 6334          # gRPC port
    use_tls: false
```

To start Qdrant locally with Docker:

```bash
docker run -p 6333:6333 -p 6334:6334 qdrant/qdrant
```

For Qdrant Cloud, set `use_tls: true` and `api_key`. If `collection` is empty, grepai derives a collection name from the project path.

See [Vector Stores](/grepai/backends/stores/) for detailed configuration options.

## Chunking Tuning

| Key | Default | If omitted or `0` | What it does |
|-----|---------|-------------------|--------------|
| `size` | `512` | `512` | Chunk budget in tokens; grepai estimates 4 characters per token. With the `ast` strategy the budget is counted in non-whitespace characters. |
| `overlap` | `50` | `50`, so `0` cannot be set | Tokens shared between neighboring chunks. Not used by `ast`. |
| `strategy` | `fixed` | `fixed` | `fixed` or `ast`. Any other name is rejected when the config is loaded. `ast` in a build without tree-sitter falls back to `fixed` and logs a warning. |
| `custom_extensions` | empty | empty | Extra file extensions to index, each with the leading dot, matched case-insensitively. Files with these extensions use the fixed chunker. |
| `max_file_size_bytes` | `1048576` (1 MB) | 1 MB | Largest file size that is indexed, in bytes. It applies to full scans and to watcher updates. |

```yaml
chunking:
  size: 512    # tokens per chunk
  overlap: 50  # tokens shared between neighboring chunks
```

- **Larger chunks**: more context per result, fewer chunks to embed.
- **Smaller chunks**: more precise matches, more chunks to embed.
- **More overlap**: better continuity across chunk boundaries, larger index.

A change to any `chunking` key applies after a re-index. Files that are already indexed are not re-chunked until they change. To apply it to the whole project, delete the index (`rm .grepai/index.gob` for the default GOB store) and run `grepai index` or `grepai watch` again.

### Chunking Strategy

> **Experimental**: the `ast` strategy may change in future releases, which can require re-indexing. `fixed` is the default and recommended strategy.

```yaml
chunking:
  strategy: ast  # "fixed" (default) or "ast"
```

- **`fixed`** (default): splits files into windows of `chunking.size` tokens, with `chunking.overlap` tokens shared between neighboring chunks.
- **`ast`**: parses the file with tree-sitter and splits it along syntax boundaries (functions, classes, declarations) using the [cAST](https://arxiv.org/abs/2506.15655) algorithm. Small neighboring nodes are merged up to the size budget, and nodes larger than the budget are split into their children. A chunk is usually a whole function or a group of related declarations.

With `ast`, `chunking.size` is still the budget, counted in non-whitespace characters (4 per token), and `chunking.overlap` is not used. Supported files are `.go`, `.py`, `.js`, `.jsx`, `.ts`, `.tsx`, `.rs`, `.c`, `.cc`, `.cpp`, `.cs`, `.css`, `.cxx`, `.elm`, `.ex`, `.exs`, `.fs`, `.h`, `.hcl`, `.hpp`, `.html`, `.hxx`, `.java`, `.kt`, `.lua`, `.ml`, `.php`, `.proto`, `.rb`, `.scala`, `.sh`, `.bash`, `.zsh`, `.sql`, `.swift`, `.tf`, `.toml`, `.yaml`, `.yml` and `.zig`. Other files, and files nested too deeply to split, use the fixed chunker.

> **Note:** `ast` requires a build with the `treesitter` build tag and CGO (`go build -tags treesitter ./cmd/grepai`). The prebuilt release binaries do not include it. Without it, grepai logs a warning and uses `fixed`.

Changing the strategy does not re-chunk files that are already indexed. To apply it to the whole project, delete the index (`rm .grepai/index.gob` for the default GOB store) and run `grepai index` or `grepai watch` again.

### Automatic Re-chunking

If a chunk is larger than the embedder's context limit, grepai splits it and retries:

1. grepai sends the chunk to the embedder.
2. If the embedder returns a context-length error, grepai splits that chunk into smaller pieces (half the size).
3. It retries, with up to 3 re-chunking attempts in total.

You will see log messages like:

```
Re-chunking large_file.go chunk 0 (attempt 1/3): context limit exceeded
Split chunk into 2 sub-chunks
```

This is a safety net: with the default `size: 512`, you should rarely see it.

## Framework Processing

`framework_processing` runs single-file components through a Node.js compiler before they are chunked and traced, and maps line numbers back to the original file.

| Key | Default | If omitted | What it does |
|-----|---------|------------|--------------|
| `enabled` | `true` | `true` | Master switch. `false` turns processing off, whatever `mode` says. |
| `mode` | `auto` | `auto` | `auto`: use the compiled output when the processor works, otherwise the raw file and a warning. `require`: stop with an error when a processor does not work. `off`: do not process. |
| `node_path` | `node` | `node` | Node.js used by the Vue processor. Accepted values: a Node.js command name resolved through `PATH` (`node`, `nodejs`, `node20`, `node.exe`), or a local absolute path outside the project and its git repository. Any other value (a relative path, a path inside the project, a network path) is ignored with a warning, and `node` is used. |
| `frameworks.vue.enabled` | `true` | `true` | Vue single-file components, compiled to TypeScript. |
| `frameworks.svelte.enabled` | `false` | `false` | Placeholder: the Svelte processor is not implemented. |
| `frameworks.astro.enabled` | `false` | `false` | Placeholder: the Astro processor is not implemented. |
| `frameworks.solid.enabled` | `false` | `false` | Placeholder: the Solid processor is not implemented. |

If the `framework_processing` section is absent, all keys take their defaults. If the section is present, each key you leave out takes its default, so `frameworks.svelte: {}` means `enabled: false` and `vue: { enabled: false }` stays off.

The Vue processor needs Node.js and `@vue/compiler-sfc`, which it loads from the project's own `node_modules`. That runs code from the repository: disable the Vue processor before indexing a repository you do not trust.

## Watcher Options

`grepai watch` reads these keys when it starts. For how the watcher works, see [File Watching](/grepai/watch-guide/).

| Key | Default | If omitted or `0` | What it does |
|-----|---------|-------------------|--------------|
| `debounce_ms` | `500` | `500` | Wait time after the last file event before the watcher processes the pending events. There is one timer for all files: each new event restarts it. There is no upper bound, so a steady stream of events postpones processing until it pauses. |
| `last_index_time` | written by grepai | — | Timestamp of the last indexing pass. At startup, a file is skipped when it is already indexed and was not modified since this time. grepai reads and rewrites it; do not edit it. |
| `discover_worktrees` | `true` | `true` | Watch linked git worktrees too. Read from the main worktree's config only. Takes effect without a restart. See [Git Worktrees](/grepai/git-worktrees/#disabling-worktree-discovery). |
| `rpg_derived_debounce_ms` | `300` | `300`; minimum `100` | How often the watcher checks for files whose RPG edges need a rebuild. Used only when `rpg.enabled` is `true`. |
| `rpg_persist_interval_ms` | `1000` | `1000`; minimum `200` | How often the RPG graph is saved to `rpg.gob` when it has unsaved changes. |
| `rpg_full_reconcile_interval_sec` | `300` | `300`; minimum `30` | How often the RPG rebuilds all of its call, import and similarity edges, whether or not code changed. |
| `rpg_max_dirty_files_per_batch` | `128` | `128`; minimum `1` | How many changed files the RPG processes per check. When more files than this pile up between two checks, the next one is a full rebuild. |

The four `rpg_*` keys are validated on every load, but they only take effect when `rpg.enabled` is `true`. A value below its minimum stops every grepai command with a message that names the key.

All keys except `discover_worktrees` are read when the watcher starts. Restart `grepai watch` after changing them. The same goes for the ignore rules and the rest of the config: the watcher does not reload them.

`config.yaml` itself is rewritten by the watcher, about every 30 seconds while there are changes, to store `last_index_time`. grepai re-reads the file before each write and changes only that key. If the file has become invalid in the meantime, for example while you were editing it, the write is skipped and the problem goes to the log. The file stays as it is, and the watcher keeps running with the settings it started with.

## Search Options

These settings change how results are ranked. They apply to `grepai search` and the MCP search tool in single-project mode. Workspace searches use the built-in defaults. None of them has a load-time default: without a `search` section they are all off.

| Key | Default | If omitted | What it does |
|-----|---------|------------|--------------|
| `boost.enabled` | `true` | off | Apply the boost rules to the scores. |
| `boost.penalties` | 17 rules | empty | Rules that lower the score of matching paths. A list of `pattern` and `factor` entries. |
| `boost.bonuses` | 3 rules | empty | Rules that raise the score of matching paths. |
| `hybrid.enabled` | `false` | off | Combine vector search with word matching. |
| `hybrid.k` | `60` | `0`, treated as `60` | Constant of the rank fusion. |
| `dedup.enabled` | `true` | off | Keep only the best-scoring chunk of each file. |

### Search Boost (enabled by default)

Multiplies each result's score by a factor based on its file path. Patterns are case-sensitive substring matches on the project-relative path. When several rules match, their factors are multiplied. The default rules lower the score of tests, mocks, fixtures, generated code and docs, and raise `/src/`, `/lib/` and `/app/`.

```yaml
search:
  boost:
    enabled: true
    penalties:
      - pattern: "_test."
        factor: 0.5
    bonuses:
      - pattern: "/src/"
        factor: 1.1
```

A `penalties` or `bonuses` list replaces the default list. It is not merged with it, and an empty list applies no rules. See [Search Boost](/grepai/search-boost/) for full documentation.

### Hybrid Search (disabled by default)

Combines vector similarity with text matching using Reciprocal Rank Fusion (RRF). `k` is the RRF constant.

```yaml
search:
  hybrid:
    enabled: true
    k: 60
```

See [Hybrid Search](/grepai/hybrid-search/) for full documentation.

### Result Deduplication (enabled by default)

When `search.dedup.enabled` is `true`, grepai keeps only the highest-scoring chunk for each file, so one large file cannot fill all the results.

```yaml
search:
  dedup:
    enabled: true
```

## Trace Options

The `trace` section decides which files get a symbol index. Call graphs and property refs are built from it.

| Key | Default | If omitted | What it does |
|-----|---------|------------|--------------|
| `trace.enabled_languages` | 27 extensions | the default list | File extensions to extract symbols from, each with the leading dot. |

```yaml
trace:
  enabled_languages:
    - .go
    - .ts
```

An empty list falls back to the defaults. The extensions must be ones the extractor knows: the list is in [Supported Languages](/grepai/trace/#supported-languages). To keep files out of every index, including the symbol index, use the top-level `ignore` list.

## RPG Options

The Repository Planning Graph is a feature-level graph over the symbol index and the chunks. It is off by default. For the commands, see [Repository Planning Graph](/grepai/rpg/).

| Key | Default | If omitted or `0` | What it does |
|-----|---------|-------------------|--------------|
| `enabled` | `false` | `false` | Build and keep the graph in `.grepai/rpg.gob`. With it on, `grepai search` and `grepai trace` results show a feature path. |
| `feature_mode` | `local` | `local` | `local` derives feature labels from symbol names with heuristics. `llm` and `hybrid` run the same code: they ask a chat model instead, and fall back to `local` when `llm_model` or `llm_endpoint` is empty. |
| `drift_threshold` | `0.35` | `0.35`, so `0.0` cannot be set | When a file changes, it moves to another place in the hierarchy only if its features changed by at least this much. Range `0.0` to `1.0`. |
| `feature_group_strategy` | `sample` | `sample` | How groups of similar symbols larger than 100 are cut down to size when similarity edges are built: `sample` keeps a random 100, `split` makes one group per directory. |
| `llm_model` | empty | empty | Chat model for `llm` and `hybrid`. |
| `llm_endpoint` | `http://localhost:11434/v1` | the default | Base URL of an OpenAI-compatible chat API. |
| `llm_api_key` | empty | empty | API key for that API. |
| `llm_timeout_ms` | `8000` | `8000` | Timeout for one request to the chat model. |
| `llm_provider` | `ollama` | `ollama` | Label shown in the watcher status output. It does not change which endpoint is called. |
| `max_traversal_depth` | `3` | `3` | Accepted for compatibility. It has no effect. |

The `rpg` values are validated when `enabled` is `true`: `drift_threshold` outside `0.0`–`1.0`, `max_traversal_depth` above `10`, or any other `feature_mode` than `local`, `hybrid`, `llm` and `feature_group_strategy` than `sample`, `split` stops every command with a message that names the key.

How the graph follows your edits is set by the `watch.rpg_*` keys in [Watcher Options](#watcher-options): `rpg_full_reconcile_interval_sec` decides how often a full rebuild runs, and `feature_group_strategy` is applied at each full rebuild.

## Ignoring Files

grepai indexes files with a supported source extension (Go, Python, JavaScript/TypeScript, Java, C/C++, Rust, PHP, Ruby, Markdown and more). It skips binary files, minified files (such as `*.min.js`) and files larger than 1 MB. To index another extension, add it to `chunking.custom_extensions` (with the leading dot). To change the 1 MB size limit, set `chunking.max_file_size_bytes` (in bytes); the new limit applies to full scans and watcher updates after a re-index.

| Key | Default | If omitted | What it does |
|-----|---------|------------|--------------|
| `ignore` | 15 names: `.git`, `.grepai`, `node_modules`, `vendor`, `bin`, `dist`, `__pycache__`, `.venv`, `venv`, `.idea`, `.vscode`, `target`, `.zig-cache`, `zig-out`, `qdrant_storage` | no config-layer ignore at all | Names or gitignore-style patterns skipped everywhere in the project. A list you write replaces the default list; it is not merged with it. |
| `external_gitignore` | empty | none | Path of one more gitignore file, applied from the project root. |

To exclude files, grepai combines these sources:

1. **`.gitignore`** files at any level of the project.
2. **`ignore`** in `config.yaml`: names or gitignore-style patterns applied from the project root.
3. **`.grepaiignore`** files at any level of the project. They use gitignore syntax and take precedence over `.gitignore`.
4. **`external_gitignore`**: an extra gitignore file outside the project (see [External Gitignore](#external-gitignore)).

Use `.grepaiignore` to exclude files from grepai without touching `.gitignore`, or to index files that Git ignores:

```gitignore
# .grepaiignore
# Do not index generated fixtures
testdata/golden/

# Index this file even though .gitignore excludes it
!config/local.example.go
```

A negation (`!pattern`) in `.grepaiignore` overrides a `.gitignore` at the same level or above. A `.gitignore` in a deeper directory still wins.

### Index Only One Folder

To index one folder and leave out the rest of its parent tree, keep the folders on the way to it out of `.grepaiignore`. grepai skips a directory that `.grepaiignore` ignores without looking inside, so a negation below such a directory has no effect. Exclude the siblings of each folder on the path instead. This file indexes only the hand-written documentation pages of a project:

```gitignore
/docs/*/
!/docs/src/
/docs/src/*/
!/docs/src/content/
/docs/src/content/*/
!/docs/src/content/docs/

/docs/src/content/docs/commands/
/docs/*.*
/docs/src/*.*
```

Each pair of lines ignores everything inside a folder except the next folder on the path. The last three lines exclude the generated command pages, and the files that sit directly in `docs/` and `docs/src/`.

Three shorter versions of this file give the wrong result:

| `.grepaiignore` | What happens |
|-----------------|--------------|
| `docs/*` and `!docs/src/content/docs/*` | Nothing under `docs/` is indexed. The first line ignores `docs/src` as well, and grepai does not look inside a directory that `.grepaiignore` ignores. |
| The same file without the leading slashes | The pages are indexed, and so is every other `docs/src/content/docs/...` path in the project, even where `.gitignore` excludes it. A leading `/` ties a pattern to the project root. |
| `!docs/src/content/docs/` without the `commands/` line | The negation also cancels `.gitignore` and the `ignore` list for that folder, so the generated pages in `commands/` are indexed too. |

A negation does reach inside a folder that `.gitignore` or the `ignore` list ignores: there grepai descends and checks each file. So `docs` in the `ignore` list, together with `!docs/src/content/docs/` in `.grepaiignore`, works as well.

The watcher builds its ignore rules once, when it starts. After a change to any of these sources, restart `grepai watch`.

## External Gitignore

Use `external_gitignore` to apply a gitignore file that lives outside the project, such as your global Git ignore file:

```yaml
external_gitignore: "~/.config/git/ignore"
```

Common locations:

- `~/.config/git/ignore` (XDG default)
- `~/.gitignore_global` (older convention)

A leading `~` expands to your home directory. Patterns apply from the project root. If the file does not exist, grepai logs a warning and continues.

## Environment Variables

grepai does **not** expand variables inside `config.yaml`. A value such as `api_key: ${OPENAI_API_KEY}` is sent literally as the key. Instead, leave `api_key` empty and set the provider's environment variable:

| Provider | Variables read (in order) |
|----------|---------------------------|
| `openai` | `OPENAI_API_KEY` |
| `openrouter` | `OPENROUTER_API_KEY`, `OPENAI_API_KEY` |
| `synthetic` | `SYNTHETIC_API_KEY`, `OPENAI_API_KEY` |
| `requesty` | `REQUESTY_API_KEY`, `OPENAI_API_KEY` |

```bash
export OPENAI_API_KEY="sk-..."
grepai watch
```

These variables are only used when `endpoint` is the provider's official endpoint (`api.openai.com`, `openrouter.ai`, `api.synthetic.new`, `router.requesty.ai`, over HTTPS, on the default port). With a custom endpoint, set `api_key` in the config: grepai refuses to send an environment key to it and stops with an error.

An `api_key` set in `config.yaml` takes precedence over the environment. Other settings, such as the provider or the backend, cannot be overridden with environment variables: edit `config.yaml` instead.

Two system variables change where `grepai watch` keeps its logs: `XDG_STATE_HOME` (Linux) and `LOCALAPPDATA` (Windows). See [Background Daemon Mode](/grepai/watch-guide/#background-daemon-mode).
