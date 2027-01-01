<p align="center">
  <img src="site/images/mark.svg" width="76" height="76" alt="Strizer">
</p>

<h1 align="center">Strizer</h1>

<p align="center">
  Fast, safe storage optimizer for Windows (with Linux engine support) and read-only AI agents.
</p>

<p align="center">
  <a href="https://salahovich.github.io/strizer/">Website &amp; Live Demo</a>
  &middot;
  <a href="https://github.com/Salahovich/strizer/releases/latest">Download</a>
  &middot;
  <a href="CHANGELOG.md">Changelog</a>
  &middot;
  <a href="docs/architecture.md">Architecture</a>
</p>

<p align="center">
  <img src="docs/overview-blocks.png" width="900" alt="Strizer Overview with 5-row interactive Blocks view">
</p>

Strizer scans millions of files in seconds, separates safe cleanup from personal decisions with deterministic rules, tracks disk growth over time, watches storage gently in the background, and pairs with read-only AI agents to catch what static rules can never know.

## Highlights

- **Overview & interactive Blocks view** — Pick all storage, a physical disk in the sidebar, or a single partition at the top. Toggle between a segmented progress bar and an interactive 5-row **Blocks** map where hovering inspects any finding and clicking picks it directly.
- **Three clear decision categories** — Horizontal cards for **Safe to delete** (regenerable caches, Recycle Bin, extra download copies), **Your decision** (stale build outputs, old installers, cross-folder duplicates with one-click copy swapping), and **Better kept** (protected Windows and VM files with safe official advice).
- **Read-only inline AI analysis** — Click **Analyze with AI** in the Hero to run **Claude Code**, **Codex**, **Gemini CLI**, **GitHub Copilot**, or **opencode** inline with live model & step tracking, compact token budgets, safe mid-run stop with partial-findings disclaimer, strict rule disjointness, and zero delete capability.
- **Explore** — Browse every partition as **Folders**, a squarified **Map** (treemap shaded by reclaimable space), or **Largest files** filtered by kind, age, and name.
- **Trends** — Daily drive snapshots, storage trajectories, days-until-full forecasts, and growing-folder attribution.
- **History** — Filter deleted items by 7 / 30 / 90 days and by partition, with bar charts, category breakdowns, and full audit rows.
- **Gentle background monitor** — Quietly checks free space and runs low-concurrency (2-worker) normal scans on a schedule to alert when thresholds are crossed. Never runs AI unattended.
- **Polished desktop UX** — 5 harmonized two-color palettes (`Strizer`, `Nebula`, `Aurora`, `Neptune`, `Pulsar`) in Light & Dark mode, full **Arabic + RTL** support, semi-blurred frosted dialogs, and a 3-step first-time welcome guide.

## Gallery

| Inline AI Analysis | Trends & Forecasts |
|---|---|
| ![Inline AI working](docs/ai-live.png) | ![Trends tab](docs/trends.png) |

| Cleanup History & Charts | Full Arabic & RTL |
|---|---|
| ![History tab](docs/history.png) | ![Arabic RTL interface](docs/arabic.png) |

| First-Time Onboarding |
|---|
| ![Welcome guide](docs/onboarding.png) |

## How Strizer keeps files safe

1. **Deletes only what you pick** — The UI sends integer scan node IDs tied to the active scan revision, never raw paths. Outdated revisions, `Keep`/`Advice` items, and changed-since-scan files are refused.
2. **Final path & symlink guard** — `internal/clean` re-verifies every real path immediately before removal, blocking Windows/system roots, user home roots, credential folders (`.ssh`, `.gnupg`, `.aws`), and symlink escapes.
3. **Recycle Bin & on-demand UAC** — Personal files and duplicate copies move to the Recycle Bin by default. Strizer runs unprivileged and triggers Windows UAC only when you explicitly delete protected Windows caches.
4. **AI is physically read-only** — `desk.Drives` exposes 11 read-only inspection & advice methods and zero delete/write methods (enforced by compile-time interface checks, reflection tests, and `internal/structure/structure_test.go`). CLI runners launch with shell/web/file tools stripped and kill the process immediately on any foreign tool call.

## Documentation

- [Architecture](docs/architecture.md) — system layers, package boundaries, data flow, and deletion safety diagrams
- [Engine & Storage Pipeline](docs/engine.md) — parallel scanner, 40+ deterministic rules, duplicate finder, Trends, and background monitor
- [Read-Only AI Agents](docs/agents.md) — 11 MCP tools, IPC door socket, locked CLI adapters, guardrails, and token budgeting
- [Interface & UX](docs/interface.md) — Wails bridge, two-color themes, 5-row Blocks gauge, Arabic RTL, and onboarding
- [Development & Releases](docs/development.md) — building, testing, structure rules, `cmd/trial` benchmark, and CI/CD pipeline

## Building from source

Requires **Go 1.26**, **Node.js 24**, and **Wails v3 (`wails3` 3.2)**.

```bash
wails3 build          # Production Windows binary -> bin/strizer.exe
wails3 dev            # Live-reloading desktop development mode
npm run dev           # In frontend/: interactive sample drive in the browser
go test ./...         # Go engine, safety validation, and structure tests
npm test              # In frontend/: TypeScript unit tests
node site/build.mjs   # Builds GitHub Pages site + embedded live demo into site/dist
```

## Layout

| Path | Role |
|---|---|
| `internal/scan` | Parallel filesystem walker with deterministic hardlink deduplication |
| `internal/kinds` | File classification (system, apps, games, developer, media, AI models, VMs) |
| `internal/rules` | 40+ declarative cleanup rules (Windows, Linux, developer caches, Recycle Bin) |
| `internal/dupes` | Two-pass partial + full SHA-256 duplicate finder |
| `internal/clean` | Path & symlink safety guard, Recycle Bin, deletion, and on-demand UAC helper |
| `internal/engine` | Core state, scan/compare orchestration, Trends, History, background monitor |
| `internal/agent`, `door`, `desk`, `review` | Read-only MCP server, local IPC socket, tool dispatcher, locked CLI runners |
| `internal/app` | Wails v3 service bridge & desktop notifications |
| `internal/structure` | Automated architecture guardrails (≤ 350 lines/file, layer rules, agent lock) |
| `frontend/src` | React + TypeScript UI with enforced folder layering |
| `site` | GitHub Pages product site with embedded live interactive demo |
