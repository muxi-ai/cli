# Changelog

## [Unreleased]

### Changed
- The LLM setup wizard suggests `openai/gpt-transcribe` for audio instead of `openai/whisper-1`, which OpenAI shuts down on February 26, 2027.
- `muxi new` and the LLM setup wizard no longer suggest models that are shut down or about to be. The new suggestions are `gpt-5.4`, `gpt-5.4-mini`, `claude-sonnet-4-6` and `gemini-3.6-flash`. They replace `gpt-5`, `gpt-5-mini`, `gpt-4o`, `gpt-4o-mini`, `claude-sonnet-4-5`, `gemini-2.0-flash` and `gemini-2.5-flash`.
- The LLM setup wizard suggests current models for Groq, xAI, DeepSeek, Together, Fireworks, Moonshot, MiniMax and GLM. The old suggestions no longer exist at these providers.

### Removed
- Anyscale is no longer in the LLM setup wizard, because its public API closed in 2024.

### Fixed
- The Azure OpenAI, AWS Bedrock and Vertex AI templates contained settings that the runtime does not read. They now show the environment variables and files it does read.

## [1.20261227.0] - 2026-12-27

### Security
- Release binaries are built with the latest Go 1.26 patch release instead of 1.26.0. This removes 34 known vulnerabilities in the Go standard library that the CLI code could reach.
- Updated `golang.org/x/net` to 0.65.0, `golang.org/x/text` to 0.45.0 and `goldmark` to 1.8.8 for their security fixes.

### Changed
- Updated `gjson` to 1.22.1, `golang.org/x/term` to 0.49.0, and the terminal UI libraries `bubbletea`, `bubbles` and `glamour` to their latest patch releases.

## 1.20261115.0 - 2026-11-15

### Fixed
- Include trigger files (`triggers/*.md`) in `muxi push` bundles. The bundle matched only `triggers/*.yaml`, but triggers are markdown, so every trigger was dropped on a registry round-trip.
- Bundle the scripts named by a trigger's `auth:` frontmatter (runtime per-trigger auth, muxi-ai/runtime#382) in `muxi push`, and keep each file's Unix mode in the bundle so the script is still executable after `muxi pull`. The runtime refuses to load a formation whose `auth` script is missing or not executable. URLs, absolute paths and paths outside the formation directory are not bundled.

## 1.20260713.0 - 2026-07-13

### Added
- `muxi tuning` command group for the formation self-improvement review flow: `show` (live MUXI.md), `pending` (suggested revision awaiting review), `apply` (promote PENDING-MUXI.md to live, opening its watch windows), and `dismiss` (discard; dismissed learnings are never re-proposed). Uses the runtime tuning admin API.
- `muxi knowledge rebuild [--agent <id>] [--source <slug>]` to force-rebuild persistent per-agent knowledge trees via POST `/knowledge/rebuild`, reporting rebuilt/failed/skipped sources per agent.
- Response envelope UI rendering in `muxi chat`: the runtime's `event: ui` SSE frame (options, action_link, and mcp_resource widgets) now renders as markdown after the response text in both the TUI and one-shot modes. Unknown widget types are skipped by design.
- `muxi validate` now understands the config surface shipped since May: the canonical `tools.allow`/`tools.deny` vocabulary (`whitelist`/`blacklist` accepted as aliases; declaring both spellings of one list, an allow-list plus a deny-list, or unknown keys inside `tools` are errors), the `tuning` block (boolean shorthand or `active`/`interval_hours`/`auto_apply` mapping), A2A extended auth types (formation-level `a2a.inbound.auth` and per-service `auth` blocks in `a2a/`: `hmac`/`openid` inbound, `hmac`/`oauth2` outbound, per-type required fields, directional hints), and structural checks for the new `tuning`, `coding`, `links`, `watch`, `proactive`, `ingestion`, `replanning`, `rbac`, `middleware`, and `aliases` blocks.
- Include `MUXI.md` in registry push bundles (operators may seed the formation's instruction file, mirroring `SOUL.md` handling) and bundle the `skills/`, `groups/`, and `transformers/` component directories in `muxi push`.
- `muxi validate` checks agent knowledge sources: `path` XOR `url`, the ten supported remote URL schemes (http, https, s3, gs, az, rsync, rsync+ssh, ftp, sftp, file), and the `agent_tree` block (`regenerate` one of manual/on-source-change/on-formation-load; local sources only). Per-source `retrieval` mode validation is deliberately deferred pending the retrieval-mode consolidation decision.

### Changed
- Exclude `PENDING-MUXI.md` from `muxi deploy` bundles: it is runtime-written tuning state, never operator-authored. The live `MUXI.md` stays bundled for first deploys; on updates the server preserves its own newer copy over the bundled one.

## 0.20260501.1 - 2026-05-01

### Fixed
- Append `?pull=true` to the registry pull-info request in `muxi pull` so the registry records each download in the `downloads` table and refreshes the formation's `total_downloads` and weekly activity charts.

## 0.20260501.0 - 2026-05-01

### Fixed
- Include `SOUL.md` and the legacy `mcp/` component directory in `muxi push` bundles so they are no longer dropped during registry round-trips.
- Recognize both `mcp/` and `mcps/` directory names when matching MCP server declarations from `formation.afs` during bundling.

### Added
- Treat new MCP spec keys `parameters` (default tool-call parameters) and `tools.whitelist`/`tools.blacklist` (catalog filtering) as valid in `muxi validate`, including a mutual-exclusivity check that reports an error when both `whitelist` and `blacklist` are declared on the same MCP server.

## 0.20260428.0 - 2026-04-28

### Fixed
- Render ordered list markers correctly in `muxi chat` assistant messages by adding the `enumeration` element to the custom glamour style, so numbered lists display as `1. Item` instead of squishing the number into the content (`1Item`).

## 0.20260424.0 - 2026-04-24

### Added
- Upload CLI release binaries to S3 (`s3://BUCKET/cli/VERSION/*`) with public-read ACL during the release workflow, mirroring the runtime's S3 distribution pattern.

### Changed
- Update CLI download URLs from `releases.muxi.org` to `pkg.muxi.org/cli/vVERSION/BINARY` across upgrade command and release workflow.

## 0.20260422.0 - 2026-04-22

### Fixed
- Prevent `muxi scheduler list` and `muxi scheduler show` from failing when the runtime returns scheduler timestamps without timezone suffixes, such as `2026-04-20T11:30:35.935869`.
- Treat timezone-less scheduler `scheduled_for` and `last_run_at` values as UTC so one-time jobs still normalize correctly in CLI output.

## 0.20260417.0 - 2026-04-17

### Fixed
- Prevent `muxi scheduler` job listing and detail views from crashing when the runtime returns timestamps with fractional seconds and timezone offsets, such as `2026-04-16T09:00:00.123456+00:00`.
- Preserve fractional timestamp precision when normalizing one-time scheduler `scheduled_for` values for CLI display and parsing.

## 0.20260416.0 - 2026-04-16

### Fixed
- Map `muxi scheduler list` and `muxi scheduler show` to the runtime scheduler job fields (`status`, `is_recurring`, `cron_expression`, `scheduled_for`, `original_prompt`, `last_run_at`, `total_failures`) so active jobs render correctly instead of appearing disabled with empty columns.
- Compute scheduler next-run values client-side for recurring cron jobs and reuse `scheduled_for` for one-time jobs when the runtime does not provide a precomputed `next_run`.

## 0.20260413.0 - 2026-04-13

### Fixed
- Align `muxi validate` with the updated MCP declaration spec by recognizing `mcps.servers` while remaining compatible with legacy `mcp.servers` manifests.
- Match MCP config files from both `mcps/` and legacy `mcp/` directories so declaration checks and required-field validation report the correct results during migration.

## 0.20260408.0 - 2026-04-08

### Fixed
- Prevent `muxi chat` from timing out on long-running streamed requests that only emit SSE keepalive comment frames during slow setup or between token gaps.
- Parse chat SSE streams using proper event-block handling so route-level `event: error` frames surface correctly and newer runtime progress/tool activity no longer gets dropped by the CLI.

## 0.20260324.0 - 2026-03-24

### Fixed
- Prevent CLI chat from hanging indefinitely while waiting for streaming events by adding a 60s timeout with a user-facing error.

## 0.20260323.0 - 2026-03-23

### Changed
- Use CDN-based release download URLs (`https://releases.muxi.org/...`) instead of direct GitHub release URLs in CLI upgrade flow and release workflow examples.

## 0.20260314.0 - 2026-03-14

### Breaking Changes
- **`muxi server` renamed to `muxi remote`** - All deployed formation management commands moved from `muxi server <action>` to `muxi remote <action>` to avoid confusion with `muxi-server` (the server daemon).

### Added
- `muxi server` now proxies to `muxi-server` binary -- forwards all args, signals, and exit codes

### Changed
- Deploy and registry bundles now skip undeclared component files (backward compat: no declarations = include all)
- `muxi validate` shows file names in errors/warnings, splits multi-line parse errors into individual entries
- Registry publish error handling: detect `{"error":true}` responses returned with 200 status

## 0.20260306.0 - 2026-03-06

### Breaking Changes
- **Explicit component declaration** - Components must now be listed in `formation.yaml` / `formation.afs` to be loaded. Files in `agents/`, `mcps/`, `a2a/` are definitions only -- the `active` field is removed.

### Added
- `muxi new agent` now auto-registers the agent in the formation manifest (`agents:` list)
- `muxi new mcp` (formation-level) now auto-registers in the formation manifest (`mcp.servers:` list)
- `muxi new a2a-service` now auto-registers in the formation manifest (`a2a.outbound.services:` list)
- `muxi validate` warns when component files exist but are not declared (won't be loaded), and errors when declared IDs have no matching file
- Formation scaffold includes commented `agents:` and `mcp:` sections showing declaration syntax
- `muxi artifacts list` - List saved artifacts grouped by formation
- `muxi artifacts open` - Open artifacts directory in file manager
- `muxi artifacts cleanup` - Remove old artifacts with `--days` and `--formation` filters
- Artifacts commands auto-scope to current formation when inside a formation directory
- File artifacts in chat: streaming and non-streaming responses save binary/text artifacts to `~/.muxi/cli/artifacts/`

### Changed
- Chat banner redesigned with new MUXI logo (gradient) and formation info panel
- Scanner buffer increased to 100MB (fixes "disconnected by peer" with large artifact responses)
- Artifacts directory changed from `~/.muxi/cli/outputs/` to `~/.muxi/cli/artifacts/`
- `ChatResponse.Response` now handles string, object, and array response formats

### Removed
- `active: true` field from all component templates (agent, MCP, A2A)

## Unreleased

### Added
- `muxi up` - Start formation in local development mode (runs from source directory)
- `muxi down` - Stop formation running in local development mode

## 0.20260126.0 - 2026-01-26

### Core Features

- **Formation Management** - Create, deploy, and manage AI agent formations
- **Interactive Chat** - TUI-based chat with streaming, markdown rendering, and slash commands
- **One-Shot Chat** - Text, voice notes, and file analysis modes
- **Server Profiles** - Multi-server support with HMAC authentication
- **Registry Integration** - Push/pull formations from the MUXI registry

### Commands

#### Scaffolding
- `muxi new formation` - Create new formation with interactive wizard
- `muxi new agent` - Add agent to formation
- `muxi new mcp` - Add MCP server (formation or agent level)
- `muxi new trigger` - Add webhook trigger
- `muxi new sop` - Add Standard Operating Procedure

#### Configuration
- `muxi config llm` - Configure LLM providers and models
- `muxi config overlord` - Configure Overlord soul and behavior
- `muxi config memory` - Configure memory settings
- `muxi config logging` - Configure logging streams
- `muxi config async` - Configure async response settings
- `muxi config a2a` - Configure Agent-to-Agent communication
- `muxi config security` - Configure user credential handling

#### Secrets
- `muxi secrets setup` - Interactive secrets wizard
- `muxi secrets set/get/list/delete` - Manage encrypted secrets

#### Development
- `muxi dev` - Run formation locally
- `muxi validate` - Validate formation configuration
- `muxi chat` - Interactive chat session
- `muxi bump` - Bump formation version

#### Deployment
- `muxi deploy` - Deploy formation to server
- `muxi remote list/get/stop/start/restart/delete/rollback` - Manage deployed formations
- `muxi logs` - Stream formation logs with filtering

#### Formation API
- `muxi info` - View formation runtime status
- `muxi agents list/show` - View agents in running formation
- `muxi mcp list/show/tools` - View MCP servers and tools
- `muxi sessions list/show/messages` - Manage user sessions
- `muxi memory status/list/add/delete/buffer` - Manage user memories
- `muxi triggers list/show/run` - View and execute triggers
- `muxi sops list/show` - View SOPs
- `muxi scheduler status/list/show/add/remove` - Manage scheduled jobs
- `muxi requests list/show/cancel` - Track chat requests

#### Registry
- `muxi login/logout` - Registry authentication
- `muxi push/pull` - Publish and download formations
- `muxi search/show` - Discover formations

#### Profiles
- `muxi profiles add/list/remove` - Manage server profiles
- `muxi formations add/list/show/remove` - Save formation configs for quick access
- `muxi set default profile/user` - Set defaults

### Technical Features

- **SSE Streaming** - Real-time progress for deploy, start, restart, rollback
- **HMAC Authentication** - Secure server communication
- **Fernet Encryption** - Local secrets encryption
- **Shell Completions** - Bash, Zsh, Fish, PowerShell with caching
- **Telemetry** - Anonymous usage analytics (opt-out available)
- **X-Muxi-SDK Header** - SDK identification for all API calls

### Platforms

- Linux (amd64, arm64)
- macOS (Intel, Apple Silicon)
- Windows (amd64, arm64)

### Installation

```bash
# Homebrew (macOS/Linux)
brew install muxi-ai/tap/muxi

# Direct download
curl -L https://github.com/muxi-ai/cli/releases/latest/download/muxi-$(uname -s | tr '[:upper:]' '[:lower:]')-$(uname -m) -o muxi
chmod +x muxi && sudo mv muxi /usr/local/bin/
```
