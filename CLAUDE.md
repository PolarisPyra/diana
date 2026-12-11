# Diana

Go/PostgreSQL port of ARTEMiS. It runs on the VPS `vultr` (ssh alias, Tailscale, port 2222).
The full server setup is in `docs/deployment.md`.

## Deploying

`deploy/deploy.sh` is a local script and is gitignored. Run it on the PC, never on the VPS:

```sh
deploy/deploy.sh               # build, upload, migrate, restart, health check
deploy/deploy.sh --rollback    # back to the previous release
deploy/deploy.sh --help
```

- The repo must have no uncommitted changes (`ALLOW_DIRTY=1` overrides that).
- Settings: `HOST=vultr` and `KEEP=5`.
- The script runs `ssh -t` plus a single `sudo bash -c`, so the user types their sudo password once. Claude has no sudo on the server, so the user runs this script.
- Server layout:
  - Releases are in `/opt/diana/releases/<utc-time>-<sha>`.
  - `/opt/diana/{bin,data,deploy}` are symlinks to the current release.
  - Config is in `/opt/diana/config` and certs in `/opt/diana/cert`.
- Health check: `systemctl is-active diana` and a 200 on `http://127.0.0.1/`. If it fails, the previous release is put back.
- Migrations are embedded in the binary (`internal/db/migrations`) and applied with `diana-db migrate`.
- The web UI is the cozynet repo (`../cozynet`). It has its own gitignored `deploy/deploy.sh` with the same flags.
- To update both, run each repo's script.

## Notes

- The game server (ports 80/8443/22345) must not use SSL or go through Cloudflare's proxy. Cabinets connect by IP.
