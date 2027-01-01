# Read-Only AI Agents

Static rules excel at known caches and standard project layouts, but they cannot recognize that `App-Setup-0.4.0.exe` is superseded by `0.6.0`, that an archive sits right beside its extracted directory, or that a crash-mapping bundle is still needed. Strizer pairs its deterministic engine with your existing AI CLI agents — strictly locked to read-only metadata inspection.

![Read-only AI agent guardrails](diagrams/agent-guardrails.svg)

## Supported agents

Strizer orchestrates five CLI agents natively from Overview's **Analyze with AI** hero action, and also exposes a standard MCP server for external editors:

| Agent | Integration | Smallest-model default |
|---|---|---|
| **Claude Code** | Locked CLI (`--strict-mcp-config`, `--tools=`, `--setting-sources=`) | Haiku at low effort (falls back if refused) |
| **Codex** | Locked CLI (`read-only` sandbox, `--ignore-user-config`, shell/exec/apps/plugins disabled) | Smallest available Codex model |
| **Gemini CLI** | Locked CLI (`--admin-policy`, `--extensions none`) | Smallest Flash model |
| **GitHub Copilot** | Locked CLI (`--disable-builtin-mcps`, `--deny-tool=shell`, `--deny-tool=write`) | Low-cost fast model |
| **opencode** | Locked CLI (`--standalone`, `--archived`, `steps: 10`, `"permission":{"*":"deny","read":"ask","strizer_*":"allow"}`) | User's configured model (`opencode.jsonc` / `model.json`) |
| **External MCP clients** | **Settings → AI agents** installs `strizer --mcp` into Claude, Codex, VS Code, Cursor, Windsurf, and opencode | Controlled by host editor |

> **Why `read: ask` on opencode?** OpenCode's hosted gateway rejects requests when every built-in tool is stripped from the schema. Allowing `read: ask` keeps the schema valid while non-interactive `run` auto-rejects any `read` attempt — and Strizer's live watcher kills the process immediately if any non-`strizer_*` tool is ever invoked.

## The 11 read-only MCP tools

Every agent communicates with Strizer over a local IPC socket (`internal/door`) into `internal/desk`, which exposes **only** these 11 metadata tools (never file contents, never delete/write APIs):

| Tool | Purpose |
|---|---|
| `how_to_review` | Returns the concise review playbook and output rules. |
| `storage_overview` | Lists scanned drives, capacities, free space, and top categories. |
| `scan_drive` | Runs a metadata scan on a drive if not yet scanned. |
| `list_findings` | Shows what Strizer's built-in rules already cover (so the agent skips them). |
| `list_leads` | Surfaces engine-computed hints: old versions, archive/folder pairs, uninstalled app leftovers. |
| `list_programs` | Lists installed applications so leftovers can be separated from active software. |
| `list_folder` | Inspects children of one folder by size, plus current drive-coverage percentage. |
| `find_files` | Searches the in-memory tree by kind, age, minimum size, text, or subfolder. |
| `look_closer` | Inspects immediate contents & metadata of up to 20 paths before making big advice. |
| `list_duplicates` | Returns already-computed duplicate groups for context. |
| `recommend` | Submits structured advice (`Title`, `Paths`, `Verdict`, `Why`, `Lost`, `Back`, `Certain`). |

## Five layers of safety guardrails

1. **Compile-time & reflection lock:** `desk.Drives` contains zero mutating methods. Both `internal/structure/structure_test.go` and `internal/desk/readonly_validation_test.go` fail CI if any delete/write import or method is introduced.
2. **Locked launch + live kill switch (`internal/review`):** Each runner strips shell, web, file-edit, and third-party MCP servers before spawning. The stream watcher inspects every tool event and immediately kills the process tree if any foreign tool appears.
3. **Rule disjointness (`internal/advise` & `internal/engine/opinions.go`):** Strizer refuses any AI recommendation that overlaps a built-in rule finding or targets a parent folder already ≥80% covered by rules — guaranteeing AI findings are genuinely new.
4. **Automatic verdict tempering:** Any `safe` suggestion touching personal media (photos, videos, documents), Git repositories, app data, or recently modified files is automatically downgraded to `your decision`. Protected system paths are refused outright.
5. **Single-agent display & safe stop:** Overview displays only the latest finished or stopped review per drive (dismissing older opinions across agents). Stopping mid-run prompts for confirmation first, preserves any recommendations already validated, and shows a clear partial-coverage disclaimer with a **Run full analysis** button.

## Token budget & live UX

- **Live inline Hero card:** Progress, current model name, step text, drive coverage, and token count stream right inside Overview's AI Hero card — findings appear only when the run finishes (or with a partial disclaimer if stopped).
- **Compact context:** `internal/agent/guide.go` enforces a 5–7 turn budget, at most one global `find_files` call, and concise single-sentence titles/reasons. Typical full-drive reviews consume ~30K–70K total tokens (instead of 600K+ from unbounded exploration) while covering 70–85%+ of allocated space.
- **Repeatable benchmark:** `cmd/trial` builds a synthetic drive with 13 real cleanup targets and 8 safety traps (including prompt-injection filenames) to score recall, zero dangerous advice, coverage, and token spend after any prompt change.
