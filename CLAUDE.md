# Diana monorepo

- `backend/`: Diana, the Go/PostgreSQL game server (port of ARTEMiS). See `backend/CLAUDE.md`.
- `frontend/`: Cozynet, a Hono API and React SPA that reads the backend's database. See `frontend/CLAUDE.md`.
- `docs/deployment.md`: fresh VPS setup. `docs/ci-cd.md`: GitHub Actions.
- `scripts/setup-ci.sh`: one-time GitHub Actions setup (secrets, deploy key, Tailscale).

Until 2026-12 these were two repos, PolarisPyra/diana and PolarisPyra/Cozynet. Both histories are kept
here (`git log -- frontend/...` works).

## Changes that cross both halves

- The schema, including `cozynet_*` tables, is in `backend/internal/db/migrations` (goose, embedded in the binary).
  The frontend never runs DDL.
- After changing SQL in `frontend/src/server` or a migration, run the frontend's SQL check against a
  freshly migrated database: `cd frontend && DATABASE_URL=... pnpm run check:sql`. Locally that's
  `postgres://aime:aime@127.0.0.1:55432/aime`.

## CI and deploying

- One workflow, `.github/workflows/ci.yml`:
  - path filters decide which halves are checked and deployed
  - `deploy-frontend` waits for `deploy-backend`, so migrations land first
  - the shared ssh/Tailscale steps are in `.github/actions/vps-access`
- From the PC: `make deploy` (backend, then frontend), or each half's `deploy/deploy.sh`.
  The whole tree must be clean (`ALLOW_DIRTY=1` overrides that).
- Never run the deploy scripts on the VPS.

## Rules

- The game server (ports 80/8443/22345) must not use SSL or go through Cloudflare's proxy. Cabinets connect by IP.
- Claude has no sudo on the VPS.
