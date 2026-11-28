---
title: Command Line Interface
description: Every grepai command and flag - what each command does, its arguments and defaults, the flags they share, and which one to reach for.
---

grepai has 16 commands. Some have subcommands. This page lists all of them with every flag, grouped by task. The **Commands** section of the sidebar has one reference page per command, generated from the binary itself.

## Command Overview

| Command | Use it to |
|---------|-----------|
| [`grepai init`](#grepai-init) | Create `.grepai/config.yaml` in the current project |
| [`grepai config`](#grepai-config) | Check `.grepai/config.yaml` for options that do not exist and values that are not allowed |
| [`grepai index`](#grepai-index) | Build or update the indexes once, then exit |
| [`grepai watch`](#grepai-watch) | Keep the indexes up to date while you edit |
| [`grepai search`](#grepai-search) | Find code with a natural-language query |
| [`grepai trace`](#grepai-trace) | Find the callers and callees of a function |
| [`grepai refs`](#grepai-refs) | Find where a property is read or written |
| [`grepai rpg`](#grepai-rpg) | See which feature code belongs to, and what sits around it |
| [`grepai status`](#grepai-status) | Show index statistics and browse the indexed files |
| [`grepai stats`](#grepai-stats) | Show the tokens saved by using grepai |
| [`grepai workspace`](#grepai-workspace) | Index and search several projects as one workspace |
| [`grepai mcp-serve`](#grepai-mcp-serve) | Run grepai as an MCP server for an AI agent |
| [`grepai agent-setup`](#grepai-agent-setup) | Add grepai instructions to an AI agent's config files |
| [`grepai completion`](#grepai-completion) | Generate a shell completion script |
| [`grepai update`](#grepai-update) | Install the latest release |
| [`grepai version`](#grepai-version) | Print the version |

`grepai` has no global flags. Every flag below belongs to one command. `grepai help <command>` shows the same reference in the terminal.

Most commands need an initialized project: run them from a directory inside one, or pass `--workspace`.

The commands that read `.grepai/config.yaml` refuse to run while the file has a problem, such as an option that does not exist, and list every problem at once. The MCP tools answer with the same list as an error. See [How Loading Works](/grepai/configuration/#how-loading-works).

## Shared Flags

The same flags appear on several commands.

### Output format

| Flag | Short | On | Effect |
|------|-------|----|--------|
| `--json` | `-j` on `search` and `stats` | `search`, `trace`, `refs`, `rpg`, `stats` | Structured JSON output, for scripts and AI agents. |
| `--toon` | `-t` | `search`, `trace`, `refs`, `rpg` | TOON output: the same data as JSON, in fewer tokens. |
| `--compact` | `-c` | `search`, `trace`, `refs` | Minimal output. On `search` it drops the code content. On `trace` and `refs` it drops the context line of each call site or access site. It requires `--json` or `--toon`. |
| `--ui` | | `trace callers`, `trace callees`, `trace graph`, `workspace status` | Interactive terminal UI. On the `trace` commands it is mutually exclusive with `--json` and `--toon`. |
| `--no-ui` | | `watch`, `status`, `stats` | Plain text instead of the interactive UI. |

### Project scope

| Flag | On | Effect |
|------|----|--------|
| `--workspace <name>` | `index`, `watch`, `search`, `trace`, `refs`, `mcp-serve` | Run against a [workspace](/grepai/workspace/) instead of the local project. |
| `--project <name>` | `search`, `trace`, `refs` | Limit a workspace run to one project. It requires `--workspace`. On `search` it can be repeated. |
| `--limit <n>` | `search` (`-n`), `rpg search` (`-n`), `rpg explore` (`-n`), `stats` (`-l`, days) | Maximum number of results. |

## Set Up a Project

### grepai init

Create `.grepai/config.yaml` in the current directory.

```text
grepai init [flags]
```

| Flag | Description |
|------|-------------|
| `-p, --provider <name>` | Embedding provider: `ollama`, `lmstudio`, `openai`, `synthetic`, `openrouter` or `requesty`. |
| `-m, --model <name>` | Embedding model. The default depends on the provider: `nomic-embed-text` for `ollama`, `text-embedding-3-small` for `openai`. `openrouter` also accepts `text-embedding-3-large` and `qwen3-embedding-8b`. |
| `-b, --backend <name>` | Storage backend: `gob`, `postgres` or `qdrant`. |
| `--inherit` | Copy the configuration from the main worktree. For git worktrees. |
| `--ui` | Run the interactive wizard instead of prompts. |
| `--yes` | Use the defaults without prompting: `ollama` with `nomic-embed-text`, and the `gob` store. |

Without flags, `grepai init` asks for the provider and the backend. It also adds `.grepai/` to `.gitignore`. See [Configuration](/grepai/configuration/) for every setting it writes, and [Git Worktrees](/grepai/git-worktrees/) for `--inherit`.

### grepai config

`config validate` checks `.grepai/config.yaml` of the current project and lists every problem it finds: an option that does not exist, a value outside the ones an option accepts, a number out of range. It takes no flags and exits with code 1 when it finds a problem.

```text
grepai config validate
```

The other commands that read the config run the same checks before they do anything. `config validate` is for after you edit the file by hand: it shows the whole list without starting anything. What is checked is in [How Loading Works](/grepai/configuration/#how-loading-works).

### grepai agent-setup

Add instructions for using grepai to the AI agent configuration files it finds: `.cursor/rules`, `.cursorrules`, `.windsurfrules`, `CLAUDE.md`, `GEMINI.md`, `AGENTS.md`. Running it again does not add the instructions twice.

```text
grepai agent-setup [flags]
```

| Flag | Description |
|------|-------------|
| `--with-subagent` | Also create the `deep-explore` subagent in `.claude/agents/`, for Claude Code. |

### grepai completion

Print a completion script for one shell: `bash`, `fish`, `powershell` or `zsh`.

```text
grepai completion <bash|fish|powershell|zsh>
```

The subcommands take no flags. Setup instructions for each shell are in [Shell Completion](/grepai/installation/#shell-completion).

## Build and Maintain the Indexes

### grepai index

Scan the project, update the vector, symbol and RPG indexes, then exit. It does not start a watcher. Unchanged files are skipped, like in the first scan of `grepai watch`.

```text
grepai index [flags]
```

| Flag | Description |
|------|-------------|
| `--workspace <name>` | Index every project of a workspace. |

`grepai index` needs the writer lock, so it cannot run while `grepai watch` is active for the same project. See [File Watching](/grepai/watch-guide/#one-time-indexing).

### grepai watch

Start the watcher in the foreground, or manage it as a background process.

```text
grepai watch [flags]
```

| Flag | Description |
|------|-------------|
| `--background` | Run in the background. |
| `--log-dir <path>` | Directory for the log files. Default: `~/.local/state/grepai/logs` on Linux (or `$XDG_STATE_HOME/grepai/logs`), `~/Library/Logs/grepai` on macOS, `%LOCALAPPDATA%\grepai\logs` on Windows. |
| `--status` | Show whether the background watcher is running. |
| `--stop` | Stop the background watcher. |
| `--workspace <name>` | Watch every project of a workspace. |
| `--no-ui` | Plain log output in the foreground, instead of the interactive UI. |

In the foreground, the watcher shows an interactive UI; press `q` to stop it. The logs are not rotated. The watcher settings are in [Watcher Options](/grepai/configuration/#watcher-options), and the full guide is [File Watching](/grepai/watch-guide/).

## Query the Indexes

### grepai search

Search the code with a query in plain English.

```text
grepai search <query> [flags]
```

| Flag | Description |
|------|-------------|
| `-n, --limit <n>` | Maximum number of results. Default: 10. |
| `--path <prefix>` | Keep only the results under this path. Without `--workspace` it is relative to the project root (`src/`). With one `--project` it is relative to that project. Otherwise it starts with a project name (`frontend/src/`). |
| `--workspace <name>` | Search a workspace. |
| `--project <name>` | Limit a workspace search to one project. It can be repeated. |
| `-j, --json` | JSON output. |
| `-t, --toon` | TOON output. |
| `-c, --compact` | Minimal output, without the code content. |

`--json` and `--toon` are mutually exclusive. Ranking is set by the [search options](/grepai/configuration/#search-options). The full guide is [Semantic Search](/grepai/search-guide/).

### grepai trace

Find who calls a function, what it calls, and the call graph around it. Matching is by symbol name.

```text
grepai trace callers <symbol> [flags]
grepai trace callees <symbol> [flags]
grepai trace graph <symbol> [flags]
```

| Flag | On | Description |
|------|----|-------------|
| `--json` | all three | JSON output. |
| `--toon`, `-t` | all three | TOON output. |
| `--compact`, `-c` | all three | Minimal output, without the call-site context. It requires `--json` or `--toon`. |
| `--ui` | all three | Interactive UI. |
| `--workspace <name>` | all three | Trace across a workspace. |
| `--project <name>` | all three | Limit a workspace trace to one project. |
| `-d, --depth <n>` | `graph` only | Maximum depth of the graph. Default: 2. |

`--json`, `--toon` and `--ui` are mutually exclusive. A symbol that is not in the index gives an empty result, not an error. The languages, the output format and the limits are in [Call Graph Analysis](/grepai/trace/).

`--mode` and `-m` are still accepted and have no effect. They print a deprecation warning: symbols are always extracted in the fast, regex mode.

### grepai refs

Find where a property or a state symbol is read or written, for example `store.uid`. This works for JavaScript and TypeScript files.

```text
grepai refs readers <symbol> [flags]
grepai refs writers <symbol> [flags]
grepai refs graph <symbol> [flags]
```

| Flag | Description |
|------|-------------|
| `--json` | JSON output. |
| `--toon`, `-t` | TOON output. |
| `--compact`, `-c` | Minimal output, without the access-site context. It requires `--json` or `--toon`. |
| `--workspace <name>` | Search a workspace. |
| `--project <name>` | Limit a workspace query to one project. |

`refs graph` returns both the readers and the writers. See [Property References](/grepai/trace/#property-references-refs).

### grepai rpg

Query the Repository Planning Graph. RPG must be enabled in the config.

```text
grepai rpg search <query> [flags]
grepai rpg fetch <node-id> [flags]
grepai rpg explore <start-node-id> [flags]
```

**`rpg search`** finds nodes by the words of their feature labels and symbol names:

| Flag | Description |
|------|-------------|
| `--kinds <list>` | Comma-separated node kinds: `area`, `category`, `subcategory`, `file`, `symbol`, `chunk`. Default: `symbol`. |
| `--scope <prefix>` | Keep only nodes whose feature path starts with this prefix, such as `cli` or `rpg/query`. |
| `-n, --limit <n>` | Maximum number of results. Default: 10. |
| `--json` | JSON output. |
| `--toon`, `-t` | TOON output. |

**`rpg fetch`** shows one node with its hierarchy and its edges. The `node-id` comes from a `search` or `explore` result.

| Flag | Description |
|------|-------------|
| `--json` | JSON output. |
| `--toon`, `-t` | TOON output. |

**`rpg explore`** walks the graph from a node.

| Flag | Description |
|------|-------------|
| `--direction <dir>` | `forward`, `reverse` or `both`. Default: `both`. |
| `-d, --depth <n>` | Maximum depth. Default: 2. |
| `--edge-types <list>` | Comma-separated edge types to follow: `feature_parent`, `contains`, `invokes`, `imports`, `maps_to_chunk`, `semantic_sim`. Default: all. |
| `-n, --limit <n>` | Maximum number of nodes. Default: 100. |
| `--json` | JSON output. |
| `--toon`, `-t` | TOON output. |

The node IDs, the edge types and examples are in [Repository Planning Graph](/grepai/rpg/). RPG options are in [RPG Options](/grepai/configuration/#rpg-options).

## Inspect the Index

### grepai status

Show the index statistics and browse the indexed files and their chunks.

```text
grepai status [flags]
```

| Flag | Description |
|------|-------------|
| `--no-ui` | Print a plain text summary instead of opening the interactive browser. |

In the browser, `Enter` opens a file or its chunks, `Esc` goes back, the arrow keys move and `q` quits.

### grepai stats

Show how many tokens grepai saved compared with a grep-based workflow. Every successful `grepai search` and `grepai trace` call adds an entry to `.grepai/stats.json`.

```text
grepai stats [flags]
```

| Flag | Description |
|------|-------------|
| `--history` | Add a per-day breakdown. |
| `-l, --limit <days>` | Number of days shown with `--history`. Default: 30. |
| `-j, --json` | JSON output. |
| `--no-ui` | Plain text instead of the interactive UI. |

### grepai workspace

Manage workspaces: several projects indexed into one shared store. The `gob` store cannot be used for a workspace.

```text
grepai workspace create <name> [flags]
grepai workspace add <workspace> <path>
grepai workspace remove <workspace> <project>
grepai workspace list
grepai workspace show <name>
grepai workspace status [name] [flags]
grepai workspace delete <name>
```

**`workspace create`**

| Flag | Description |
|------|-------------|
| `--backend <name>` | `postgres` or `qdrant`. |
| `--provider <name>` | `ollama`, `openai` or `lmstudio`. |
| `--model <name>` | Embedding model. |
| `--endpoint <url>` | Embedder endpoint. |
| `--dsn <dsn>` | PostgreSQL DSN, with `--backend postgres`. |
| `--qdrant-endpoint <url>` | Qdrant endpoint. Default: `http://localhost`. |
| `--qdrant-port <port>` | Qdrant gRPC port. Default: 6334. |
| `--collection <name>` | Qdrant collection name. Empty: automatic. |
| `--from <path>` | Read the store and embedder settings from a JSON or YAML file. |
| `--ui` | Run the interactive wizard. |
| `--yes` | Use defaults for what you do not set, and skip the prompts. |

**`workspace status`**

| Flag | Description |
|------|-------------|
| `--ui` | Show the status of every workspace in an interactive UI. |

`workspace add`, `remove`, `list`, `show` and `delete` take no flags. `add` takes an absolute path and derives the project name from the directory name. `remove` takes the project name, not its path. `delete` removes the entry from `~/.grepai/workspace.yaml` only; the indexed data stays in PostgreSQL or Qdrant.

The full guide is [Workspace Management](/grepai/workspace/).

## Automation and Maintenance

### grepai mcp-serve

Run grepai as an MCP server over stdio, for an AI agent.

```text
grepai mcp-serve [project-path] [flags]
```

| Argument or flag | Description |
|------------------|-------------|
| `project-path` | Optional. A project directory that holds `.grepai/config.yaml`. Without it, grepai searches for `.grepai/` from the current directory. |
| `--workspace <name>` | Serve a workspace. No local `.grepai/` is needed. |

The tools and the client configuration are in [MCP Integration](/grepai/mcp/).

### grepai update

Install the latest grepai release from the project's GitHub releases. It downloads the binary for your platform, checks the checksum and replaces the current binary.

```text
grepai update [flags]
```

| Flag | Description |
|------|-------------|
| `--check` | Only report whether an update is available. |
| `--force` | Install even when the current version is the latest. |

If you installed grepai with a package manager, update it the same way. See [Updating](/grepai/installation/#updating).

### grepai version

Print the version.

```text
grepai version
```

It takes no flags.
