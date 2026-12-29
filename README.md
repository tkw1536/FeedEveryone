# FauLunch

A fast, clean website for checking daily lunch menus, prices, nutrition info, and trends across FAU canteens and cafeterias — in English and German.

## Development

Menu data lives in a SQLite database, updated via `./cmd/sync` and served via `./cmd/serve`.

- **Backend:** Go, embedded templates/assets, pure-Go SQLite (`glebarez/sqlite` + GORM), OpenAPI/Swagger UI (`/api/`).
- **Frontend:** Vanilla HTML, CSS, and JS in `api_server/` with no build step.
- **Tooling:** `golangci-lint` (`.golangci.yml`) for Go; strict TypeScript checking (`@ts-check` + `tsconfig.json`) and Prettier (`.prettierrc.json`) for JS/CSS.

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
npm run e2e              # Playwright E2E + axe-core checks
npm run lint             # frontend + backend lint
```

## Deployment

Multi-arch images are published to GHCR on `main` and `v*.*.*` tags:

```sh
docker run -p 8080:8080 -v ./data:/data ghcr.io/tkw1536/faulunch:latest
```

- The container runs as `www-data` (`82:82`) and writes to `/data` (syncing every `12h`).
- With `read_only: true`, mount a writable `/tmp` (`tmpfs: [/tmp:mode=1777]`) for SQLite temp files.
- See `faulunch -h` / `cmd/serve` for available flags.
