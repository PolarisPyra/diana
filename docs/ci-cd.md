# CI/CD for Diana and Cozynet

Both repos use the same setup: GitHub Actions checks every push and pull request, and pushes to
`main` deploy to the VPS once the checks pass. Each repo deploys itself with its own
`deploy/deploy.sh`, the same script you can run from your PC.

## What runs

| | Diana (`.github/workflows/ci.yml`) | Cozynet (`.github/workflows/ci.yml`) |
|---|---|---|
| Checks | gofmt, go vet, go test against PostgreSQL, build, `bash -n` on the deploy scripts | typecheck, build, `bash -n`, every SQL query PREPAREd against Diana's schema |
| Deploy | build, upload, pg_dump, migrate, restart, health check, switch back on failure | build, upload, install prod deps, switch, restart, health check, switch back on failure |
| When | push to `main` (not docs-only changes), or by hand | push to `main` (not `.md`-only changes), or by hand |

- Pull requests run the checks only. Forks never see the deploy secrets.
- Deploys of the same repo queue instead of overlapping.
- The deploy job is off until the repo variable `DEPLOY_ENABLED` is `true`. `deploy/setup-ci.sh` sets it.
- **Roll back from GitHub:** Actions → CI → Run workflow → `rollback`.
- **Roll back from the PC:** `deploy/deploy.sh --rollback` in that repo.
- Cozynet's lint isn't part of the checks yet: `pnpm lint` reports 70 old errors.

## How the runner reaches the server

The VPS only accepts ssh over Tailscale, on port 2222. Each deploy job:

1. joins the tailnet as an ephemeral node tagged `tag:ci`, using a Tailscale OAuth client
2. connects as your user with a deploy key that only works from tailnet addresses
   (`from="100.64.0.0/10,..."`) and can't forward ports or get a terminal (`restrict`)
3. checks the server against a stored host key (`StrictHostKeyChecking yes`)
4. runs `deploy/deploy.sh`

Diana needs root to install a release. The deploy doesn't use a root shell. It uses one fixed
command, `/usr/local/sbin/diana-release`, which is a copy of `deploy/diana-release.sh`. A
sudoers rule lets your user run that command without a password. The helper:
- only accepts a tarball with `bin/`, `data/` and `deploy/` in it, and no links
- backs up the database first
- puts the old release back if migrations or the health check fail

Cozynet only needs `systemctl restart cozynet`, which already has its own sudoers rule.

## One-time setup

### 1. Tailscale

In the admin console:

1. **Policy file:** let `tag:ci` exist and reach the VPS on port 2222. With the default allow-all
   policy, only `tagOwners` is needed.

   ```jsonc
   "tagOwners": { "tag:ci": ["autogroup:admin"] },
   "hosts":     { "vultr": "100.104.213.51" },
   "grants": [
     // keep your existing grants, and add:
     { "src": ["tag:ci"], "dst": ["vultr"], "ip": ["tcp:2222"] }
   ]
   ```

2. **Settings → OAuth clients → Generate:**
   - Scope: **Auth Keys: write**
   - Tag: `tag:ci`
   - Keep the client ID and secret for step 3.

### 2. Diana's release helper **(PC, asks for your sudo password once)**

```sh
cd ~/Projects/diana && deploy/deploy.sh --install-helper
```

Run it again whenever `deploy/diana-release.sh` changes. CI doesn't update the helper; only
you can, because it runs as root.

### 3. GitHub secrets and variables **(PC, once per repo)**

```sh
cd ~/Projects/diana   && deploy/setup-ci.sh
cd ~/Projects/cozynet && deploy/setup-ci.sh
```

Each run:
- creates the `production` environment, limited to `main`
- makes a deploy key for that repo and adds it to `~/.ssh/authorized_keys` on the VPS
- stores the host key and address
- asks for the Tailscale client ID and secret
- for Cozynet, copies `CDN_URL` and `TURNSTILE_SITE_KEY` from `.env.production.local`
- turns deploys on

Running it again rotates the deploy key.

| Name | Kind | Where |
|---|---|---|
| `SSH_PRIVATE_KEY`, `SSH_KNOWN_HOSTS`, `TS_OAUTH_CLIENT_ID`, `TS_OAUTH_SECRET` | secret | environment `production` |
| `SSH_HOST`, `SSH_PORT`, `SSH_USER` | variable | environment `production` |
| `DEPLOY_ENABLED` | variable | repo |
| `CDN_URL`, `TURNSTILE_SITE_KEY` (Cozynet) | variable | repo |

**Optional:** to approve each deploy by hand, go to Settings → Environments → production →
Required reviewers.

## Day to day

| What | How |
|---|---|
| Deploy | push to `main` |
| Deploy from the PC | `deploy/deploy.sh` in that repo |
| Roll back | Actions → CI → Run workflow → `rollback`, or `deploy/deploy.sh --rollback` |
| What's live (Diana) | `deploy/deploy.sh --status` |
| Turn deploys off | `gh variable set DEPLOY_ENABLED --body false` in that repo |
| Rotate a deploy key | `deploy/setup-ci.sh` again |
| Revoke a deploy key | delete its `github-actions-<repo>` line from `~/.ssh/authorized_keys` on the VPS |
| Database backup from a deploy | `/var/backups/diana/aime-<time>.dump`, next to the nightly ones |

## Troubleshooting

| Symptom | Cause |
|---|---|
| Deploy job skipped | `DEPLOY_ENABLED` isn't `true`, or the run wasn't on `main` |
| Tailscale step fails | OAuth client is missing the Auth Keys write scope or `tag:ci`, or `tag:ci` has no `tagOwners` entry |
| ssh times out | the policy doesn't let `tag:ci` reach the VPS on tcp:2222 |
| `Host key verification failed` | the VPS's host key changed; run `deploy/setup-ci.sh` again |
| `sudo: a password is required` (Diana) | the helper or its sudoers rule is missing: `deploy/deploy.sh --install-helper` |
| `sudo: a password is required` (Cozynet) | `/etc/sudoers.d/cozynet` is missing the `systemctl restart cozynet` rule |
| `backup failed, nothing changed` | `diana-backup.service` failed: `journalctl -u diana-backup` on the VPS |
