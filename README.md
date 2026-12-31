<p align="center">
  <img src="images/logo/logo.svg" alt="FeedEveryone logo" width="200"><br>
  <small>Logo adapted from <a href="https://github.com/MariaLetta/free-gophers-pack">Free Gophers Pack</a> by Maria Letta (<a href="https://github.com/MariaLetta/free-gophers-pack/blob/master/LICENSE">CC0</a>). FeedEveryone is not associated with FAU or Studierendenwerk Erlangen-Nürnberg.</small>
</p>

<h1 align="center">FeedEveryone</h1>

> A fast, clean website for checking daily lunch menus, prices, nutrition info, and trends across canteens and cafeterias of Friedrich-Alexander-Universität Erlangen-Nürnberg — in English and German. Data is sourced from the public XML feeds of [Studierendenwerk Erlangen-Nürnberg](https://www.werkswelt.de/). This is an independent project; all information is provided without guarantee.

- Daily menus & calendar navigation
  - Dietary badges & allergen/additive footnotes
  - Price & nutrition sorting
  - Menu statistics & dietary mix charts
- Mobile- & screen-reader-friendly
  - Works without JavaScript
- English & German, light & dark modes
- No tracking, ads, or external assets
- Public JSON API & OpenAPI docs (`/api/`)

## Screenshots

<p align="center">
  <img src="images/screenshots/index.png" alt="Front page (mobile)" height="540">
  <img src="images/screenshots/menu.png" alt="Menu page with sorting (mobile)" height="540">
  <img src="images/screenshots/stats.png" alt="Statistics dietary mix (mobile, dark mode)" height="540">
</p>

## Architecture & Development

Menu data lives in a SQLite database, updated via `./cmd/sync` and served via `./cmd/serve`.

- **Backend:** Go, embedded templates/assets, pure-Go SQLite (`glebarez/sqlite` + GORM), OpenAPI/Swagger UI (`/api/`).
- **Frontend:** Vanilla HTML, CSS, and JS in `api_server/` with no build step.
- **Tooling:** `golangci-lint` (`.golangci.yml`) and `air` (`.air.toml` for `cmd/devserver`) for Go; strict TypeScript checking (`@ts-check` + `tsconfig.json`), Prettier (`.prettierrc.json`), Playwright (`tests/`), and Lighthouse CI (`lighthouserc.cjs`) for frontend E2E and quality audits.

```sh
go run ./cmd/sync data.sqlite
go run ./cmd/serve -debug data.sqlite

npm ci
npm run dev              # live-reload dev server with dummy data (air)
npm run dummy            # dummy server without live reload
npm run format           # format JS, CSS, TS, and Go
npm run frontend:lint    # typecheck + format check
npm run frontend:format  # auto-format JS, CSS, and TS
npm run backend:lint     # golangci-lint + format check
npm run backend:format   # auto-format and fix Go (golangci-lint)
npm run backend:test     # go test ./...
npm run e2e              # Playwright E2E tests
npm run lighthouse       # Lighthouse CI audits (perf, a11y, best practices, SEO)
npm run screenshots      # regenerate README screenshots in images/screenshots/
npm run icons            # regenerate PNG icons in images/logo/
npm run lint             # frontend + backend lint
```

## Deployment

Multi-arch images are published to GHCR:

```sh
docker run -p 8080:8080 -v ./data:/data ghcr.io/tkw1536/feedeveryone:latest
```

- The container runs as `www-data` (`82:82`) and writes to `/data` (syncing every `12h` by default; override with `SYNC_INTERVAL`).
- With `read_only: true`, mount a writable `/tmp` (`tmpfs: [/tmp:mode=1777]`) for SQLite temp files.
- See `feedeveryone -h` / `cmd/serve` for available flags.
