# Strizer

Fast, safe storage optimizer for Windows (with Linux engine support). Scans millions of files in seconds, separates safe cleanup from decisions with deterministic rules, watches storage gently in the background, and pairs with read-only AI agents to uncover what rules cannot know.

**Product page & interactive demo:** [salahovich.github.io/strizer](https://salahovich.github.io/strizer/)

## What it does

| Area | Highlights |
|---|---|
| **Overview** | Pick all storage, a physical disk from the sidebar, or a single partition at the top. One Hero gauge shows reclaimable space, three horizontal category cards (`Safe to delete`, `Your decision`, `Better kept`) switch a single findings pane below, and duplicates appear right alongside rules with one-click copy swapping. |
| **Inline AI analysis** | Click **Analyze with AI** in the Hero to run your chosen agent inline inside Overview. Progress streams live without showing partial findings until finished, and Strizer strictly filters out anything already covered by rules. |
| **Explore** | Browse any drive as **Folders**, interactive **Map** (squarified treemap), or **Largest files** filtered by kind, age, and name. |
| **Background monitor** | Gently tracks free space and runs a low-concurrency (2-worker) normal scan on a schedule while Strizer is open, alerting via in-app banners and native OS notifications when thresholds are crossed. Never runs AI automatically. |
| **Settings & Themes** | Cosmic-style two-column Settings (`Appearance`, `Search`, `Monitoring`, `AI agents`, `About`) with 5 harmonized two-color palettes (`Strizer`, `Nebula`, `Aurora`, `Neptune`, `Pulsar`) in Light and Dark mode. |

## How it keeps files safe

- **Deterministic rules & duplicate engine:** Hardlinks, overlapping rules, and duplicates are ordered deterministically by path so unchanged drives produce identical results every time. Installed games, app folders, and Git repositories are excluded from duplicate suggestions.
- **No paths from the UI:** The frontend and agents send scan node IDs, never raw paths. Outdated scan revisions are refused.
- **Final path guard:** `internal/clean` re-verifies every real path immediately before deletion — blocking system folders, home roots, and symlink escapes.
- **Recycle Bin by default:** User-picked files and duplicate copies move to the Recycle Bin; only regenerable caches delete permanently (clearly labeled before confirmation).
- **On-demand elevation:** Runs without admin rights and prompts Windows UAC only when you explicitly delete protected Windows caches.

## Read-only AI agents

Strizer supports **Claude Code**, **Codex**, **Gemini CLI**, **GitHub Copilot**, and **opencode** using each tool's smallest model at low effort, plus MCP integration for other apps under **Settings → AI agents**.

Hard safety guardrails:
1. **11 read-only tools only:** `desk.Drives` exposes zero delete/write methods (enforced by `internal/structure/structure_test.go`).
2. **Locked-down CLI launch:** Agents start without shell, web, or third-party tools; any foreign tool call immediately terminates the agent.
3. **Rule disjointness & verdict tempering:** Strizer refuses anything already covered by rules (including parent folders ≥80% rule-covered) and downgrades risky `safe` advice on personal media, repos, or app data to `your decision`.
4. **Metadata only:** Agents only see names, sizes, dates, and paths — never file contents.

## Build

Requires Go 1.26, Node 24, and `wails3` 3.2.

```bash
wails3 build          # bin/strizer.exe
wails3 dev            # live-reloading desktop dev mode
npm run dev           # in frontend/: interactive sample drive in browser
go test ./...         # Go engine, safety guardrails, and structure tests
npm test              # in frontend/: unit tests
node site/build.mjs   # builds GitHub Pages site + embedded live demo in site/dist
```

## Code layout

| Folder | Responsibility |
|---|---|
| `internal/scan` | Parallel filesystem walker with deterministic hardlink deduplication |
| `internal/kinds` | File classification (system, apps, games, developer, media, models, VMs) |
| `internal/rules` | 40+ declarative cleanup rules (Windows, Linux, developer tools) |
| `internal/dupes` | Two-pass partial + full SHA-256 duplicate finder |
| `internal/clean` | Path safety guard, Recycle Bin, deletion, and on-demand UAC helper |
| `internal/engine` | Core state, continuous scan/compare pipeline, AI validation, background monitor |
| `internal/agent`, `door`, `desk`, `review` | Read-only MCP server, IPC socket, agent tool answers, locked CLI runners |
| `internal/app` | Wails v3 service bridge & desktop notifications |
| `frontend/src` | React + TypeScript interface (layer boundaries enforced by `internal/structure`) |
| `site` | GitHub Pages product site with embedded live Strizer demo |
