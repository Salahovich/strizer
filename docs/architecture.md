# Architecture

Strizer is split into a headless Go storage engine (`internal/*`), a thin Wails v3 desktop bridge (`internal/app`), and a layered React + TypeScript interface (`frontend/src`). The engine can run without a window — used identically by the desktop app, the MCP server, the `cmd/trial` benchmark, and automated tests.

![Strizer architecture overview](diagrams/engine-parts.svg)

## Layering & automated guardrails

Every architectural boundary is enforced in CI by [`internal/structure/structure_test.go`](../internal/structure/structure_test.go):

| Guardrail | Enforcement |
|---|---|
| **Focused files** | `TestNoFileIsTooLong` fails if any `.go`, `.ts`, `.tsx`, `.js`, `.mjs`, `.css`, `.html`, `.md`, or `.nsi` file exceeds **350 lines**. |
| **Window-free engine** | `TestTheEngineDoesNotKnowTheWindow` forbids every package under `internal/` (except `internal/app`) from importing Wails or `internal/app`. |
| **Read-only agent boundary** | `TestAgentsCannotReachAnythingThatDeletes` blocks `internal/desk`, `internal/agent`, `internal/review`, and `internal/leads` from importing `internal/clean` (and blocks `desk`/`leads` from `os`, `os/exec`, `syscall`), and audits every method on `desk.Drives` against an explicit read-only allowlist. |
| **Strict UI layers** | `TestTheInterfaceKeepsItsLayers` prevents lower frontend layers (`lib`, `backend`, `icons`, `ui`) from importing page folders, and prevents cross-page coupling. |

## Backend packages

| Package | Responsibility | Must not |
|---|---|---|
| `internal/model` | Wire types shared across engine, Wails bindings, store, and frontend (`Volume`, `Finding`, `Choice`, `Plan`, `Result`, `Trend`, `Past`, `Settings`, `Review`). | Import engine, disk, or Wails. |
| `internal/disk` | OS adapters (`*_windows.go`, `*_linux.go`): volumes, disks, installed programs, Recycle Bin, open processes, UAC elevation. | Hold application state. |
| `internal/scan` | Parallel filesystem walker building a compact in-memory `Tree` indexed by `int32` node IDs, with deterministic hardlink deduplication. | Read file contents or mutate disk. |
| `internal/kinds` | Extension & folder classifier (system, apps, games, developer, media, archives, AI models, virtual machines). | Touch the filesystem. |
| `internal/rules` | 40+ declarative cleanup rules (Windows caches, Recycle Bin, developer caches, stale `node_modules`/build outputs, browser/Electron profiles). | Delete anything or mutate the scan tree. |
| `internal/dupes` | Two-pass duplicate finder (size group → partial hash → full SHA-256) excluding apps, games, and Git repos. | Delete files or recommend unsafe copies. |
| `internal/leads` | Pre-computed heuristics for AI agents (superseded installers, archive-beside-folder pairs, leftovers of uninstalled apps). | Import `os`, `os/exec`, or `internal/clean`. |
| `internal/advise` | AI recommendation sanitizer: strips markdown/backticks, trims word counts, enforces rule disjointness, and tempers risky verdicts. | Mutate disk. |
| `internal/clean` | Final path & symlink guard (`Guard`), safe recursive `Eraser`, and elevated helper (`--as-admin`) restricted to named Windows rules. | Accept unvalidated paths from agents. |
| `internal/store` | Atomic JSON persistence in app config dir (`settings.json`, `history.json`, `opinions.json`, `reviews.json`, daily size snapshots). | Depend on engine logic. |
| `internal/engine` | Core orchestrator: scan/compare jobs, deterministic findings, `Plan` / `Clean`, `Trends`, `History`, `Advise`, and gentle background `Monitor`. | Import Wails or `internal/app`. |
| `internal/desk` | Read-only tool dispatcher implementing the 11 agent tools strictly through the narrow `desk.Drives` interface. | Import `internal/clean`, `os`, `os/exec`, or `syscall`. |
| `internal/door` | Local Unix-domain IPC socket allowing the MCP stdio bridge (`strizer --mcp`) to talk to the running Strizer instance. | Expose write endpoints. |
| `internal/agent` | MCP server (`mcp-go`), tool schemas, review system prompt (`guide.go`), and client configuration installers (Claude, Codex, VS Code, Cursor, Windsurf, opencode). | Import `internal/clean` or `internal/engine`. |
| `internal/review` | Locked-down CLI runner & live stream watcher for Claude Code, Codex, Gemini CLI, GitHub Copilot, and opencode. | Import `internal/clean` or `internal/engine`. |
| `internal/app` | Wails v3 service methods, live event emitter, desktop notifications, and window bootstrap. | Contain business logic. |

## Deletion safety pipeline

Nothing on disk is ever touched by a path sent from the UI or from an AI agent. Every deletion passes through five deterministic checkpoints:

![Deletion safety pipeline](diagrams/deletion-safety.svg)

1. **Revision & ID lookup (`engine.order`)** — Choices carry `(volume, revision)` plus integer `scan.ID`s or `(findingID, placeIndexes)`. If the drive changed since the scan, `ErrOld` is returned immediately.
2. **Verdict & mode gate** — Findings with `Verdict == Keep` or `How == Advice` are refused before planning. Protected Windows rules require explicit UAC elevation via the named-rule helper.
3. **Final path & symlink guard (`clean.Guard`)** — `Check` and `CheckWay` resolve symlinks and reject drive roots, `Windows`/`System32`, home roots, `.ssh`/`.gnupg`/`.aws`, and cloud placeholders.
4. **Freshness & duplicate-twin re-check** — Individually chosen files and duplicate copies must still match their scanned size and modification time; for duplicates, the designated keep-copy is also verified unchanged so Strizer can never delete the last intact copy.
5. **Audited removal & live tree settle** — Personal files and duplicates move to the OS Recycle Bin by default; only regenerable caches delete permanently (clearly declared in `Plan` first). Every removed item is settled out of the in-memory tree and recorded in `history.json`.

## Frontend architecture

`frontend/src` follows a strict unidirectional dependency DAG:

```
lib  ↔  backend  →  icons  →  ui  →  { overview, explore, trends, history, agents, clean, files, settings }  →  app
```

- `backend/` automatically detects whether it runs inside Wails (`window._wails`) or a standalone browser (such as `npm run dev` or the GitHub Pages live demo), seamlessly switching between live Wails bindings and a rich in-memory sample drive (`sample.ts` / `sampleDrive.ts`).
- `lib/` owns formatting (`format.ts`), localization (`lang.ts`, `ar.ts`, `arMore.ts`), theme/palette persistence (`useTheme.ts`), and shared motion hooks (`useSlidingMark.ts`).
- `ui/` provides reusable primitives (`Gauge` with Bar & 5-row Blocks modes, `Dialog` with frosted backdrop, `Segmented`, `Notice`, `Progress`).
