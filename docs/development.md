# Development & Releases

## Prerequisites

- **Go 1.26+**
- **Node.js 24+** (with npm)
- **Wails v3 CLI (`wails3` 3.2+)** for building or running the desktop window
- Windows 10/11 (WebView2) for full desktop builds; Linux is supported for engine development and CI testing

## Common commands

```bash
# Run all Go tests (engine, rules, dupes, clean, desk, review, structure)
go test -count=1 ./internal/...

# Run the 100% deletion & read-only AI safety validation suites verbosely
go test -v -count=1 ./internal/engine -run TestValidation
go test -v -count=1 ./internal/desk -run TestValidation

# Vet all Go packages
go vet ./internal/... ./cmd/...

# Frontend typecheck, unit tests, and production bundle
cd frontend
npm run typecheck
npm test
npm run build

# Run the interactive sample drive in a browser (no Wails needed)
npm run dev

# Build the GitHub Pages site + embedded live demo -> site/dist
node site/build.mjs

# Build the desktop Windows binary -> bin/strizer.exe
wails3 build
```

## Safety & structure verification

Before merging or releasing, every change must pass:

1. **Architecture guardrails (`internal/structure`):**
   - No source or doc file over 350 lines.
   - No Wails imports inside the engine.
   - Zero mutating methods or forbidden imports reachable from AI agents.
   - Strict frontend folder layering.
2. **100% safety validation tests:**
   - [`internal/engine/safety_validation_test.go`](../internal/engine/safety_validation_test.go) hashes every file on a populated test drive before and after `Clean`, proving that **only** the user's explicit selection is removed and every unselected sibling, second drive, stale revision, `Keep`/`Advice` finding, protected path, symlink target, modified file, and altered duplicate keep-copy remains 100% byte-for-byte intact.
   - [`internal/desk/readonly_validation_test.go`](../internal/desk/readonly_validation_test.go) reflects over `desk.Drives`, invokes all 11 MCP tools plus malicious/prompt-injection inputs against a populated drive, and proves 100% byte-for-byte SHA-256 disk identity before and after.
   - [`internal/review/review_test.go`](../internal/review/review_test.go) proves all 5 CLI runners launch locked down and abort immediately on any foreign tool call.
3. **Agent prompt benchmark (`cmd/trial`):**
   - Builds a synthetic drive containing 13 genuine cleanup targets and 8 safety traps (including prompt-injection filenames) so any change to `internal/agent/guide.go` can be scored objectively for recall, zero dangerous advice, coverage, and token cost.

```bash
go run ./cmd/trial -agent claude-code
go run ./cmd/trial -agent opencode
```

## CI, Release & Website pipelines

GitHub Actions automates verification, releases, and the GitHub Pages site under [`.github/workflows/`](../.github/workflows/):

| Workflow | Trigger | What it does |
|---|---|---|
| `checks.yml` | Push, PR, or called by `release.yml` | Runs **Interface & website** (`tsc`, `vitest`, `vite build`, `site/build.mjs`), **Engine (Windows)**, **Engine (Linux)**, and **Build Windows release** (`Strizer-<version>-windows-amd64-setup.exe` NSIS installer + `.zip`). |
| `release.yml` | Push to `master` | Checks `frontend/package.json` version. If `v<version>` has no GitHub Release yet, runs `checks.yml`, hashes the Windows installer, attaches a Sigstore build provenance attestation, publishes the GitHub Release, and calls `site.yml`. |
| `site.yml` | Push to `site/**`, `frontend/**`, or called by `release.yml` | Queries the latest published release metadata, compiles `frontend/` into an embedded live demo, builds `site/dist`, and deploys to GitHub Pages (`https://salahovich.github.io/strizer/`). |

### Cutting a new release

1. Update the version string in:
   - `frontend/package.json` (`"version"`)
   - `frontend/src/backend/sample.ts` (`version`)
   - `build/config.yml` (`info.version`)
   - `build/windows/info.json` (`file_version`, `product_version`, `FileVersion`, `ProductVersion`)
   - `build/windows/wails.exe.manifest` (`assemblyIdentity version`)
2. Document the release in [`CHANGELOG.md`](../CHANGELOG.md).
3. Run all Go, frontend, safety validation, and site builds locally.
4. Push to `master` — `release.yml` automatically validates, publishes `v<version>` with SHA-256 + provenance, and redeploys the website & live demo.
