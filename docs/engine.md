# Engine & Storage Pipeline

The storage engine (`internal/engine` and its leaf packages) turns raw drives into deterministic findings, duplicate groups, storage trends, and safe cleanup plans — without ever reading file contents during scanning.

![Scan, rules, duplicates, and monitor pipeline](diagrams/scan-pipeline.svg)

## 1. Parallel metadata scanner (`internal/scan`)

- Walks every directory concurrently with bounded worker goroutines (`Walk` / `WalkWith`), collecting only filename, logical size, allocated size, modification time, file flags (dir, symlink, cloud placeholder), and inode/file-index identity.
- **Deterministic hardlink deduplication:** Windows and Linux hardlinks share the same file identity. Before counting allocated bytes, Strizer sorts paths deterministically so the exact same hardlink copy owns the size on every restart — guaranteeing zero number drift between runs.
- **Compact `Tree`:** Every node receives an `int32` `scan.ID` with parent/child slices and rolled-up subtree totals. After one 6–11 s pass over ~1.6M files, Overview, Explore, Treemap, Largest files, Rules, and AI tools all query RAM instantaneously.

## 2. Deterministic rules engine (`internal/rules`)

Over 40 declarative rules inspect the in-memory `Tree` using three strategies:

| Strategy | Examples |
|---|---|
| **Known locations** | `$Recycle.Bin` (`bin`, **Safe**), Windows Temp, `go-build`, npm/pnpm/yarn/pip/cargo/uv/NuGet/Gradle/Maven/JetBrains caches, GPU shader caches, crash dumps, Windows Update & Delivery Optimization caches. |
| **Structural shape** | Browser & Electron profiles identified by canonical cache subtrees (`Cache`, `Code Cache`, `GPUCache`, `Service Worker`) — covering dozens of apps without one rule per vendor. |
| **Proof + age** | `node_modules`, Rust `target/`, Python `.venv`, and build folders are only surfaced inside verified projects untouched for a configurable grace period (default 60 days), and always under **Your decision**. |

Every finding declares:
- **Verdict:** `safe` (regenerates automatically or already in Recycle Bin), `look` (your decision), or `keep` (informational only — `WinSxS`, `hiberfil.sys`, pagefiles, WSL/VM virtual disks).
- **Consequence fields:** `Why` (what it is), `Lost` (what happens if removed), `Back` (how to recreate it), and `How` (`delete`, `recycle`, or `advice`).
- **Determinism:** Places within each rule and overlapping rule claims are resolved in deterministic path order, so scanning an unchanged disk repeatedly produces byte-identical totals.

## 3. Two-pass duplicate finder (`internal/dupes`)

Duplicates run right after a scan completes and merge directly into Overview's cleanup categories instead of living in a separate silo:

1. **Candidate filter:** Skips zero-byte/small files, symlinks, cloud placeholders, installed applications, games (`Program Files`, `Steam`, etc.), and Git repositories so Strizer never suggests breaking an installed app or checkout.
2. **Fast two-pass hashing:** Groups candidates by exact byte size, hashes small head/middle/tail windows first, and computes full SHA-256 only for remaining collisions.
3. **Smart split & keep choice:**
   - **Extra copies of files (`Safe`)** — Obvious download duplicates or copy-suffixed names (`file (1).pdf`, `Copy of ...`).
   - **Same file in several places (`Your decision`)** — Identical files across distinct folders, with the oldest/cleanest path marked `Keep` and a one-click **Keep the other one** swap in the UI.

## 4. Cleanup, Recycle Bin & on-demand UAC (`internal/clean`)

- **Default unprivileged operation:** Strizer runs as a standard user.
- **On-demand elevation:** Three Windows system rules (`Windows Update cache`, `Delivery Optimization`, `Windows temp`) require admin rights. When chosen, the confirmation dialog labels the elevated portion clearly, then spawns `strizer.exe --as-admin <rule-id...>` via Windows UAC. The helper accepts **only** known rule IDs (never raw paths) and verifies freshness before deleting.
- **Cancellation safety:** Cancelling mid-cleanup stops after the current item, settles only what was removed, preserves untouched selections on remaining drives, and writes an accurate history record.

## 5. Trends & forecasting (`internal/engine/trends.go`, `internal/store`)

- After each scan, `store` records a daily per-volume snapshot (`Total`, `Used`, `Free`, plus top folder sizes).
- `Engine.Trends()` computes growth deltas, rolling daily growth rates, estimated **days until full** (or stable/shrinking state), and top growing folders per partition and across all storage.
- The **Trends** tab visualizes volume trajectories alongside growing folders (replacing the old Overview growth list).

## 6. Gentle background monitor (`internal/engine/monitor.go`)

- Runs quietly in the background while Strizer is open (configurable interval and free-space/reclaimable thresholds in **Settings → Monitoring**).
- Uses a low-concurrency **2-worker** normal scan (`WalkWith`) so it never pegs CPU or disk I/O.
- Emits in-app alert banners and native OS notifications when a drive crosses configured thresholds.
- **Never** triggers AI analysis automatically — AI runs strictly on explicit user click.
