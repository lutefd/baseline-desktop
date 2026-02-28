# baseline-desktop

Desktop app for Baseline analytics and opponent metadata using Wails + Svelte + TypeScript.

## Quick start

1. Install dependencies:
   - Go 1.23+
   - Wails CLI v2
   - Node 20+
2. Install frontend deps:
   - `cd frontend && npm install`
3. Run in dev:
   - `wails dev`
4. Build macOS app:
   - `wails build`

## MVP scope

- First-run settings (base URL + API token + connection test)
- Read-only analytics views (dashboard, trends, correlations)
- Opponents list + detail
- Opponent metadata edit via `/v1/sync/push`
- Online-first with cached fallback
