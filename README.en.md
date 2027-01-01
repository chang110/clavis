# Clavis

Clavis is an open-source admin framework: **GoFrame v2** backend + **Vue Vben Admin 5** (Element Plus) frontend.

> Status: `0.1.0` in development. See [CHANGELOG.md](./CHANGELOG.md) and [docs/roadmap.md](./docs/roadmap.md).

## Features

- Auth: JWT access token + HttpOnly refresh Cookie (rotation, logout blacklist, optional Redis)
- Authz: built-in RBAC (user → role → menu/button permissions & API permissions)
- Routing: backend-driven menu tree, Vben `accessMode: 'backend'`
- Modules: user, role, menu, API, dictionary, plus an example module
- Databases: MySQL 8 primary, SQLite optional

## Quick Start

```bash
# backend (default SQLite)
cd server && go run main.go db:init && go run main.go

# frontend
cd web && pnpm install && pnpm dev:ele
```

Default account: `admin / 123456` (change it after first login).

## Documentation

Chinese documentation lives in `docs/` (start with [README.md](./README.md) and [AGENTS.md](./AGENTS.md) for contributors/AI agents). Key docs: [architecture](./docs/architecture.md), [extension guide](./docs/extension.md), [configuration](./docs/configuration.md), [design spec](./docs/superpowers/specs/2027-01-01-clavis-design.md).

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md) and [AGENTS.md](./AGENTS.md).

## Acknowledgements

- [GoFrame](https://github.com/gogf/gf) (MIT)
- [Vue Vben Admin](https://github.com/vbenjs/vue-vben-admin) (MIT)
- [Element Plus](https://github.com/element-plus/element-plus) (MIT)

See [THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md) for third-party licenses.

## License

[MIT](./LICENSE) © 2027 Clavis Authors
