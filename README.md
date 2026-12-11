# Diana

[![CI](https://github.com/PolarisPyra/diana/actions/workflows/ci.yml/badge.svg)](https://github.com/PolarisPyra/diana/actions/workflows/ci.yml)

An arcade network server for SEGA ALL.Net games and its web UI, in one repo.

| Folder | What | Stack |
|---|---|---|
| [`backend/`](backend/) | Diana, the game server: a Go/PostgreSQL port of ARTEMiS, plus `diana-db` (migrations, MySQL import) and `diana-read` (static data import) | Go, PostgreSQL |
| [`frontend/`](frontend/) | Cozynet, the web UI: a React SPA and the Hono API it talks to, reading the backend's database | TypeScript, React, Vite, Hono, Node |
| [`docs/`](docs/) | [deployment.md](docs/deployment.md) (fresh VPS setup) and [ci-cd.md](docs/ci-cd.md) (GitHub Actions) | |
| [`scripts/`](scripts/) | `setup-ci.sh`, the one-time GitHub Actions setup | bash |

The database schema, including the frontend's `cozynet_*` tables, lives in
`backend/internal/db/migrations`. Adding a game version usually touches both halves; keeping
them in one repo means one commit, one CI run and one deploy, with the migrations applied
before the new frontend goes live.

## Getting started

Needs Go (see `backend/go.mod`), Node 24, pnpm 10 and PostgreSQL.

```sh
git clone https://github.com/PolarisPyra/diana && cd diana
make install        # frontend dependencies
make build          # backend/bin/* and frontend/build
make check          # gofmt, vet, tests, typecheck (and the SQL check if DATABASE_URL is set)
```

Development for each half is described in [backend/README.md](backend/README.md) and
[frontend/README.md](frontend/README.md).

## Deploying

Pushes to `main` deploy what changed, the backend first. From the PC:

```sh
make deploy                       # backend, then frontend
backend/deploy/deploy.sh --rollback
frontend/deploy/deploy.sh --rollback
```

See [docs/ci-cd.md](docs/ci-cd.md) and [docs/deployment.md](docs/deployment.md).

## Licenses

- `backend/` is under the WTFPL (see [backend/LICENSE](backend/LICENSE)), with third-party
  notices in [backend/THIRD_PARTY_NOTICES.md](backend/THIRD_PARTY_NOTICES.md).
- `frontend/` has no license file yet.
