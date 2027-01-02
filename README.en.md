# Clavis

Clavis is an open-source admin framework: **GoFrame v2** backend + **Vue Vben Admin 5** (Element Plus) frontend.

> Current release: `0.1.0` (released 2027-01-02; see [CHANGELOG.md](./CHANGELOG.md) and [docs/roadmap.md](./docs/roadmap.md)).

## Features

- Auth: JWT access token + HttpOnly refresh Cookie (rotation, concurrent-replay protection, logout blacklist, optional Redis)
- Authz: built-in RBAC (user → role → menu/button permissions & API permissions); unregistered protected routes are denied by default (fail-closed)
- Routing: backend-driven menu tree, Vben `accessMode: 'backend'`
- Modules: user, role, menu, API, dictionary, stats, plus an example article module
- Frontend: Vben 5.7 trimmed to a single `web-ele` app (Element Plus) with login, dashboard stats, and user/role/menu/API/dictionary/article management pages
- Databases: MySQL 8 primary, SQLite optional
- Deployment templates: `deploy/` Docker Compose stack (MySQL 8 + optional Redis + server + Nginx web), multi-stage images, and `make deploy-check`
- Engineering conventions: extension guide, docs-in-sync, license compliance, CI (server + web + docs/license/deployment template checks), AI collaboration guide (`AGENTS.md`)

## Tech Stack

| Layer | Technology |
|---|---|
| Backend | Go (≥ 1.25), GoFrame v2, MySQL 8 / SQLite |
| Frontend | Vue 3, Vite, TypeScript, Element Plus, Vue Vben Admin 5.7.0, pnpm 10.33.4 (Node ^22.18.0 or ^24.0.0) |
| Deployment | Docker Engine + Docker Compose v2, MySQL 8.4, Redis 7 (optional), Nginx 1.27 |

## Quick Start

> Local development requires Go ≥ 1.25, Node ^22.18.0 or ^24.0.0, and pnpm 10.33.4; SQLite is the default, so MySQL is not required.

```bash
# backend (from repo root): prepare env and initialize SQLite
cp server/.env.example server/.env
# edit server/.env: set GF_JWT_SECRET to a random value of at least 32 bytes (openssl rand -hex 32)
cd server
go run main.go db:init
go run main.go

# frontend (another terminal, from repo root)
cd web
npx -y pnpm@10.33.4 install --frozen-lockfile
npx -y pnpm@10.33.4 dev:ele
```

Alternatively export `GF_JWT_SECRET=$(openssl rand -hex 32)` instead of creating `server/.env` (the backend rejects empty, short, or placeholder secrets).

Backend at http://127.0.0.1:8000 (API prefix `/api/v1`, OpenAPI at `/api.json` and `/swagger`), frontend at http://localhost:5777 (dev proxy `/api` → `http://127.0.0.1:8000`).

Default account: `admin / 123456` (change it after first login).

Smoke test: after initializing and starting the backend, run `bash server/hack/smoke.sh` (requires `curl` and `node` or `python3`). Frontend checks: `cd web && npx -y pnpm@10.33.4 check:type && npx -y pnpm@10.33.4 build:ele`.

### Docker Compose Deployment

```bash
cp deploy/.env.example deploy/.env
# edit deploy/.env: replace MYSQL_ROOT_PASSWORD and MYSQL_PASSWORD, and set GF_JWT_SECRET from openssl rand -hex 32
docker compose -f deploy/docker-compose.yml --env-file deploy/.env up -d --build
```

Open http://127.0.0.1:8080 (change `HTTP_PORT` if needed); first start runs idempotent `db:init`, and the default admin is `admin / 123456`. See the [deployment guide](./docs/deployment.md) for HTTPS, optional Redis, upgrades, rollbacks, and backups (Chinese).

## Checks

```bash
# backend
cd server && go vet ./... && go test ./... && go build ./...
# frontend
cd web && npx -y pnpm@10.33.4 check:type && npx -y pnpm@10.33.4 build:ele
# docs, deployment templates, and licenses (repo root)
node scripts/check-docs.mjs
make deploy-check
make license-check
```

## Documentation

Chinese documentation lives in `docs/` (start with [README.md](./README.md) and [AGENTS.md](./AGENTS.md) for contributors/AI agents). Key docs: [architecture](./docs/architecture.md), [extension guide](./docs/extension.md), [frontend guide](./docs/frontend.md), [configuration](./docs/configuration.md), [deployment guide](./docs/deployment.md), [roadmap](./docs/roadmap.md), [design spec](./docs/superpowers/specs/2027-01-01-clavis-design.md).

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md) and [AGENTS.md](./AGENTS.md).

## Acknowledgements

- [GoFrame](https://github.com/gogf/gf) (MIT)
- [Vue Vben Admin](https://github.com/vbenjs/vue-vben-admin) (MIT)
- [Element Plus](https://github.com/element-plus/element-plus) (MIT)

See [THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md) for third-party licenses.

## License

[MIT](./LICENSE) © 2027 Clavis Authors
