# Clavis

Clavis is an open-source admin framework: **GoFrame v2** backend + **Vue Vben Admin 5** (Element Plus) frontend.

> Status: `0.1.0` in development. See [CHANGELOG.md](./CHANGELOG.md) and [docs/roadmap.md](./docs/roadmap.md).

## Features

- Auth: JWT access token + HttpOnly refresh Cookie (rotation, concurrent-replay protection, logout blacklist, optional Redis)
- Authz: built-in RBAC (user → role → menu/button permissions & API permissions); unregistered protected routes are denied by default (fail-closed)
- Routing: backend-driven menu tree, Vben `accessMode: 'backend'`
- Modules: user, role, menu, API, dictionary, stats, plus an example article module
- Frontend: Vben 5.7 trimmed to a single `web-ele` app (Element Plus) with login, dashboard stats, and user/role/menu/API/dictionary/article management pages
- Databases: MySQL 8 primary, SQLite optional
- Engineering conventions: extension guide, docs-in-sync, license compliance, CI (server + web + docs/license), AI collaboration guide (`AGENTS.md`)

## Tech Stack

| Layer | Technology |
|---|---|
| Backend | Go (≥ 1.25), GoFrame v2, MySQL 8 / SQLite |
| Frontend | Vue 3, Vite, TypeScript, Element Plus, Vue Vben Admin 5.7.0, pnpm 10.33.4 (Node ^22.18.0 or ^24.0.0) |

## Quick Start

> The backend `server/` provides the GoFrame foundation and business modules (auth, user, role, menu, API, dictionary, stats, example articles, with idempotent seeds and a smoke script); the frontend `web/` is fully integrated with Vben trimmed to a single app.

```bash
# backend (default SQLite)
cd server
go run main.go db:init
export GF_JWT_SECRET=$(openssl rand -hex 32)   # or set a >=32-byte secret in server/.env
go run main.go

# frontend (another terminal)
cd web
npx -y pnpm@10.33.4 install --frozen-lockfile
npx -y pnpm@10.33.4 dev:ele
```

Backend at http://127.0.0.1:8000 (API prefix `/api/v1`, OpenAPI at `/api.json` and `/swagger`), frontend at http://localhost:5777 (dev proxy `/api` → `http://127.0.0.1:8000`).

Default account: `admin / 123456` (change it after first login).

Smoke test: after initializing and starting the backend, run `bash server/hack/smoke.sh` (requires `curl` and `node` or `python3`). Frontend checks: `cd web && npx -y pnpm@10.33.4 check:type && npx -y pnpm@10.33.4 build:ele`.

## Documentation

Chinese documentation lives in `docs/` (start with [README.md](./README.md) and [AGENTS.md](./AGENTS.md) for contributors/AI agents). Key docs: [architecture](./docs/architecture.md), [extension guide](./docs/extension.md), [frontend guide](./docs/frontend.md), [configuration](./docs/configuration.md), [design spec](./docs/superpowers/specs/2027-01-01-clavis-design.md).

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md) and [AGENTS.md](./AGENTS.md).

## Acknowledgements

- [GoFrame](https://github.com/gogf/gf) (MIT)
- [Vue Vben Admin](https://github.com/vbenjs/vue-vben-admin) (MIT)
- [Element Plus](https://github.com/element-plus/element-plus) (MIT)

See [THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md) for third-party licenses.

## License

[MIT](./LICENSE) © 2027 Clavis Authors
