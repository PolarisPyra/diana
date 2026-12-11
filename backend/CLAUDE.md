# Diana

Go/PostgreSQL port of ARTEMiS. It runs on the VPS `vultr` (ssh alias, Tailscale, port 2222).
This is `backend/` of the monorepo (see `../CLAUDE.md`). Server setup is in `../docs/deployment.md`;
CI/CD is in `../docs/ci-cd.md`.

## Deploying

Pushes to `main` that change `backend/` deploy automatically after CI passes (`../.github/workflows/ci.yml`),
once `../scripts/setup-ci.sh` has been run. Running it by hand from the PC (never on the VPS):

```sh
deploy/deploy.sh                    # build, upload, pg_dump, migrate, restart, health check
deploy/deploy.sh --rollback         # back to the previous release
deploy/deploy.sh --status           # current release and the ones kept
deploy/deploy.sh --install-helper   # (re)install the server helper; asks for sudo password
```

- The server side is `deploy/diana-release.sh`, installed as `/usr/local/sbin/diana-release`.
  - A sudoers rule in `/etc/sudoers.d/diana-release` lets `polaris` run it without a password.
  - After editing `deploy/diana-release.sh`, the user has to rerun `--install-helper`. CI can't update it.
  - Claude has no sudo on the server.
- What the helper does:
  - checks the tarball
  - unpacks it to `/opt/diana/releases/<utc-time>-<sha>`
  - runs `diana-backup.service` and stops if the backup fails
  - switches `/opt/diana/{bin,data,deploy}` and runs `diana-db migrate` as `diana`
  - restarts Diana and waits for a 200 on `http://127.0.0.1/`
  - if migrate or the health check fails, switches back and deletes the failed release
- Settings: `HOST=vultr`, `KEEP=5`, `ALLOW_DIRTY=1`.
- Config is in `/opt/diana/config` and certs in `/opt/diana/cert` (root:diana 750, unreadable without sudo).
- Migrations are embedded in the binary (`internal/db/migrations`).
- The web UI is `../frontend`, which has its own `deploy/deploy.sh`. `make deploy` at the root runs both,
  backend first. The Go module is `github.com/PolarisPyra/diana/backend`.

## Notes

- The game server (ports 80/8443/22345) must not use SSL or go through Cloudflare's proxy. Cabinets connect by IP.
