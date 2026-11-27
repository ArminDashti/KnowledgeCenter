# Knowledge Center WebUI

Vue 3 + Vite + TypeScript + Tailwind 4 PWA for the Knowledge Center API.

## Structure

- `/` — overview: totals, four section cards, latest entries
- `/topic/:key` — one section (`history`, `tech`, `science`, `engineering`) with a full-width
  grid of **Category · Title · Text · Created at**, search, and pagination

The Category column shows each entry's subcategory (for example `Propulsion` under Tech or
`Military History` under History). Each entry opens in a right-hand drawer with the full text
and a link to the source.

The UI is browse-only. Content is added through the API, for example
`POST /api/entries` with `{ "title", "text", "category", "subcategory", "url" }`.

## Setup

```powershell
npm install
npm run dev
```

Vite proxies `/api` to `http://127.0.0.1:8091`. Override with `API_PROXY_TARGET`, or set
`VITE_API_BASE_URL` when the API lives elsewhere.

## Design

- Warm paper palette with topic accents, serif display type, mono metadata
- Light and dark palettes via `light-dark()`; the sidebar toggle cycles System → Light → Dark
  and stores the choice
- Responsive: sidebar on desktop, sticky header with section pills on mobile
- Production build enables `vite-plugin-pwa` (manifest + Workbox)

## Docker

The image builds the static bundle and serves it with nginx, proxying `/api` to the `api`
compose service:

```powershell
docker network create knowledge-center-net
docker compose up -d --build
```
