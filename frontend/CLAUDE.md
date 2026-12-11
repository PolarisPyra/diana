# Cozynet

Hono API and React SPA. It reads Diana's PostgreSQL database and runs on the VPS `vultr` next to Diana.
Server setup is in `deploy/README.md` and in `../diana/docs/deployment.md`.

## Deploying

`deploy/deploy.sh` is a local script and is gitignored. Run it on the PC, never on the VPS:

```sh
deploy/deploy.sh               # build, upload, install prod deps, switch, restart, health check
deploy/deploy.sh --rollback    # back to the previous release
```

- The repo must have no uncommitted changes (`ALLOW_DIRTY=1` overrides that).
- Settings: `HOST=vultr`, `APP=/opt/cozynet` and `KEEP=5`.
- It needs `.env.production.local` (gitignored) with `CDN_URL` and `TURNSTILE_SITE_KEY`, which are baked into the bundle.
- Server layout:
  - Releases are in `/opt/cozynet/releases/<utc-time>-<sha>`, with the `current` symlink pointing at the live one.
  - Releases are owned by `polaris:cozynet`.
  - Secrets are in `/etc/cozynet/cozynet.env`.
- Restarting is `sudo systemctl restart cozynet`, which polaris can run without a password through sudoers. No password prompt is needed.
- Health check: `/api/` on 127.0.0.1:3000 answers 401. If it doesn't, the script rolls back on its own.
- The game server is the diana repo (`../diana`). It has its own gitignored `deploy/deploy.sh` with the same flags.
- To update both, run each repo's script.
