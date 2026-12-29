# FauLunch

A fast, clean website for checking daily lunch menus, prices, nutrition info, and trends across FAU canteens and cafeterias — in English and German.

## Architecture & Development

Menu data lives in a SQLite database, updated via `./cmd/sync` and served via `./cmd/serve`.

- **Backend:** Go, embedded templates/assets, pure-Go SQLite (`glebarez/sqlite` + GORM), OpenAPI/Swagger UI (`/api/`).
- **Frontend:** Vanilla HTML, CSS, and JS in `api_server/` with no build step.
- **Linting:** `npm` with strict TypeScript checking (`@ts-check` + `tsconfig.json`) and Prettier (`.prettierrc.json`).

```sh
go run ./cmd/sync data.sqlite
go run ./cmd/serve -debug data.sqlite
go test ./...

npm ci
npm run lint
npm run format
```

## Deployment

Multi-arch images are published to GHCR on `main` and `v*.*.*` tags:

```
docker run -p 8080:8080 ghcr.io/tkw1536/faulunch:latest
```