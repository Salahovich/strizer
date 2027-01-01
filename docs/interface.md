# Interface & UX

Strizer's desktop UI is built with React 19, TypeScript, and plain modular CSS (`frontend/src/styles/`), communicating with Go through Wails v3 bindings (`frontend/src/backend/`). When opened in a standard browser (`npm run dev` or the live GitHub Pages demo), it automatically runs against an interactive in-memory sample drive with zero native dependencies.

## Navigation & layout

- **Sidebar:** Houses physical storage devices (clicking a disk filters the whole app to that disk; clicking again or choosing **Show all** returns to all storage), main navigation (**Overview**, **Explore**, **Trends**, **History**, **Settings**), and the **Scan** action anchored in the sidebar footer above the History divider. Collapses smoothly into a compact icon rail with optimistic state updates and zero label transition delay.
- **Top partition strip:** Shared identically across **Overview** and **Explore**, sizing each partition proportionally so switching views keeps exact spatial orientation and zero button shift.
- **Frameless titlebar:** Custom window chrome with `--wails-draggable: no-drag` on interactive controls so clicks never get swallowed by OS window dragging.

## Overview: Hero, Blocks view & horizontal cards

- **Hero banner:** Highlights **Safe to delete** bytes as the primary figure, alongside live **after cleaning up** projections (`664 GB free → 700 GB after cleaning up`), the **Analyze with AI** trigger, and a sliding toggle between:
  - **Bar view:** Proportional segmented bar distinguishing used space (`--accent`), safe cleanup (`--go` solid), and your decisions (`--go` hatched).
  - **5-row Blocks view (`Gauge.tsx`):** 160 interactive cells (`5 × 32`) mapped proportionally to used space and individual findings. Hovering any cleanup block reveals its finding name, category, and size in the live readout; clicking picks or unpicks that finding directly.
- **Inline AI Hero card:** Expands in-place above the category cards while an agent runs, displaying the active model, live step animation, inspected coverage, and tokens spent — then transitions cleanly into the validated AI findings card with **Pick the AI's choices**.
- **Three horizontal category cards:** **Safe to delete**, **Your decision**, and **Better kept** sit side-by-side and drive a single focused findings list below. Row checkboxes reveal cleanly on hover (staying visible once picked), and expanding a row shows structured **Why / Without it / To get it back / Places** details without vertical jumping.

## Explore, Trends & History

- **Explore:** Switch between **Folders** (sortable tree with **Ask an agent about this folder**), **Map** (squarified treemap shaded by reclaimable ratio), and **Largest files** (filtered by kind, age, and substring).
- **Trends:** Per-partition and aggregate storage growth charts, daily delta readouts, estimated days until full, and top growing folders.
- **History:** 7 / 30 / 90-day sliding period filter, selectable partition cards (defaulting to All devices), SVG bar chart of reclaimed space over time, category breakdown, and full audit log.

## Visual system: strict 2-color discipline

Strizer pairs one calm theme accent (`--accent`) for chrome and used space with one fixed Hero gold (`--go`) reserved strictly for reclaimable space and primary optimization actions:

| Palette | Accent family | Hero gold (`--go`) | Modes |
|---|---|---|---|
| **Strizer** (default) | Clean cobalt blue | Fixed Strizer gold | Light & Dark |
| **Nebula** | Violet-indigo | Fixed Strizer gold | Light & Dark |
| **Aurora** | Emerald-teal | Fixed Strizer gold | Light & Dark |
| **Neptune** | Deep ocean cyan | Fixed Strizer gold | Light & Dark |
| **Pulsar** | Rose-magenta | Fixed Strizer gold | Light & Dark |

All modal dialogs (`dialog::backdrop`, `dialog`) and floating panels use frosted translucent surfaces (`backdrop-filter: blur()`) so background context stays softly visible without visual noise.

## Arabic, RTL & Onboarding

- **Full Arabic localization (`lang.ts`, `ar.ts`, `arMore.ts`):** Supports **System**, **English**, and **العربية** in **Settings → Appearance**. Switching sets `dir="rtl"` and logical CSS properties across the entire app while isolating numeric byte sizes, drive letters (`C:`), file paths, and time-series charts in LTR so numbers and paths never reverse. Changing between `System` and an already-active language persists without reloading.
- **3-step Welcome Guide (`Onboarding.tsx`):** Greets first-time users with a concise walkthrough of read-only scanning, Safe vs. Your decision categories, and locked read-only AI agents. Persists `onboarded: true` in settings and can be reopened anytime from **Settings → About → Show welcome guide**.
- **Cosmic-style Settings:** Two-column layout (`Appearance`, `Search`, `Monitoring`, `AI agents`, `About`) with unified sliding pill motion (`useSlidingMark`), 1px row dividers, zero-jump keyed tab switching, and prefetched agent detection.
