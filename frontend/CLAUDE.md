# Cozynet

Hono API and React SPA. It reads Diana's PostgreSQL database and runs on the VPS `vultr` next to Diana.
This is `frontend/` of the monorepo (see `../CLAUDE.md`). Server setup is in `deploy/README.md` and
`../docs/deployment.md`; CI/CD is in `../docs/ci-cd.md`.

## Deploying

Pushes to `main` that change `frontend/` deploy automatically after CI passes (`../.github/workflows/ci.yml`),
after the backend deploy, once `../scripts/setup-ci.sh` has been run. Running it by hand from the PC (never on the VPS):

```sh
deploy/deploy.sh               # build, upload, install prod deps, switch, restart, health check
deploy/deploy.sh --rollback    # back to the previous release
```

- The tree must be clean (`ALLOW_DIRTY=1` overrides that).
- Settings: `HOST=vultr`, `APP=/opt/cozynet`, `KEEP=5`.
- It needs `.env.production.local` (gitignored) with `CDN_URL` and `TURNSTILE_SITE_KEY`, which are baked
  into the bundle. In CI they come from repo variables.
- Server layout:
  - Releases are in `/opt/cozynet/releases/<utc-time>-<sha>`, with `current` as a symlink to the live one.
  - Releases are owned by `polaris:cozynet`.
  - Secrets are in `/etc/cozynet/cozynet.env`.
- Restarting uses `sudo -n systemctl restart cozynet`, which is passwordless through `/etc/sudoers.d/cozynet`.
- Health check: `/api/` on 127.0.0.1:3000 answers 401. If it doesn't, the script switches back.
- CI runs:
  - `pnpm typecheck` (must stay at 0 errors)
  - the build
  - `pnpm check:sql` against a database migrated with `../backend/internal/db/migrations` from the same commit
- Known SQL failures (pop'n) are listed in `scripts/check-sql.ts` as `KNOWN_FAILURES`.
- Lint is not in CI yet: it reports 70 old errors.
- The game server is `../backend`. `make deploy` at the root deploys both, backend first.
