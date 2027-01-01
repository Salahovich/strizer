# Changelog

All notable changes to Strizer are documented here. Releases follow [Semantic Versioning](https://semver.org/).

## [0.2.2] - 2026-04-21

### Added
- **Signed in-app updates** — Checks a cryptographically signed Ed25519 release feed (`latest.json`), verifies SHA-256 checksums on download and again before install, and updates Strizer silently in place.
- **What's New dialog & Sidebar badge** — Shows a subtle `Update ready` badge above History & Settings with a frosted What's New dialog and one-click **Restart now**.
- **Settings → About update controls** — Manual **Check now** with live download progress, automatic twice-daily checks, install-on-quit toggle, and full Arabic RTL support.

## [0.2.1] - 2026-04-21

### Added
- **Windows NSIS installer (`Strizer-0.2.1-windows-amd64-setup.exe`)** — Per-user Windows 10/11 installer (`%LOCALAPPDATA%\Programs\Strizer`, no administrator required) with Start Menu & optional Desktop shortcuts, automatic WebView2 runtime check, branded side banner, and a clean Add/Remove Programs uninstaller.
- **Graceful `--quit` signal** — Allows the Windows installer and uninstaller to close a running Strizer instance cleanly before updating or removing files.

### Changed
- **GitHub Release & website downloads** — Primary download button now delivers the Windows NSIS installer alongside the zipped standalone executable, with Sigstore provenance and SHA-256 verification.

## [0.2.0] - 2026-04-21

### Added
- **Trends tab** — Daily per-volume storage snapshots, growth charts, days-until-full forecasting, and growing-folder attribution (absorbing Overview's previous growth section).
- **Upgraded History tab** — 7 / 30 / 90-day sliding filter, selectable partition cards (defaulting to All devices), reclaimed-space SVG bar charts, category breakdowns, and volume attribution on legacy & new entries.
- **Interactive 5-row Blocks view** — Toggleable Bar / Blocks storage gauge in Overview (160 interactive cells mapped to findings with live hover breakdown and click-to-pick).
- **Full Arabic & RTL support** — Complete Arabic localization with automatic `dir="rtl"`, BiDi isolation for byte sizes/drive letters/paths, and smart language switching without redundant reloads.
- **First-time onboarding** — 3-step frosted welcome guide explaining scan safety, decision categories, and read-only AI (reopenable anytime from **Settings → About**).
- **Stop-with-disclaimer AI flow** — Confirmation dialog when stopping an active AI review, plus a partial-findings banner showing inspected coverage and a one-click **Run full analysis** action.
- **100% safety validation test suite** — End-to-end SHA-256 filesystem snapshot tests verifying user-only deletion invariants and zero disk mutation across all 11 read-only MCP tools.
- **Architecture documentation & SVG diagrams** — Cosmic-style docs (`docs/architecture.md`, `docs/engine.md`, `docs/agents.md`, `docs/interface.md`, `docs/development.md`) with dot-grid diagrams and sample screenshots.

### Changed
- **Recycle Bin moved to Safe** — `$Recycle.Bin` is now classified under **Safe to delete** so reclaiming already-deleted trash is one click away.
- **Single-run AI display** — Overview displays only the latest finished or stopped AI review per drive, preventing stale recommendations from prior agents from mixing together.
- **Live AI model readout** — Displays the exact model currently running inside the inline AI Hero card from the moment analysis starts.
- **Token budget optimization** — Reduced typical OpenCode/small-model token usage by ~6x (from ~600K down to ~69K tokens at 86% drive coverage) via compact tool payloads, explicit drive IDs, and strict turn/step budgets.
- **Semi-blurred frosted popups** — Applied `backdrop-filter: blur()` across all modal dialogs and floating panels.

### Fixed
- **OpenCode gateway 429 & silent failure reversion** — Preserved `read: ask` permission schema so OpenCode's gateway accepts locked Strizer runs, and ensured failed AI runs always show their error banner instead of silently reverting to prior findings.
- **Harmonized two-color palettes** — Fixed orange/gold drift across all five palettes (`Strizer`, `Nebula`, `Aurora`, `Neptune`, `Pulsar`) so every theme pairs one accent with Strizer's fixed Hero gold.
- **Layout & selection stability** — Fixed row checkbox clicking vs expand behavior, eliminated vertical jitter when switching partitions or expanding rows, and aligned frameless titlebar drag regions.

## [0.1.0] - 2026-04-15

### Added
- Initial public release of Strizer for Windows (with Linux engine support).
- Parallel metadata scanner with deterministic hardlink deduplication.
- 40+ declarative cleanup rules across Windows, Linux, browsers, Electron apps, and developer toolchains, plus two-pass SHA-256 duplicate detection.
- Inline read-only AI review for Claude Code, Codex, Gemini CLI, GitHub Copilot, and opencode, plus local MCP server for external editors.
- Overview with sidebar disk picker, top partition strip, Hero gauge, and horizontal category cards.
- Explore view with Folders, squarified Treemap, and Largest files filter.
- Gentle 2-worker background storage monitor with configurable alerts.
- Cosmic-style two-column Settings, five themes in Light and Dark mode, GitHub Actions CI/Release pipeline, and GitHub Pages site with embedded live demo.
