# CI/CD

The repo has one workflow, `.github/workflows/ci.yml`. It checks every push and pull request,
and pushes to `main` deploy to the VPS once the checks pass. Each half deploys with its own
script, the same one you can run from your PC: `backend/deploy/deploy.sh` and
`frontend/deploy/deploy.sh`.

## What runs

| Job | Runs when | What it does |
|---|---|---|
| `changes` | always | works out which halves changed (`.md` files and `backend/docs` don't count) |
| `backend-check` | `backend/` or the workflow changed | gofmt, go vet, go test against PostgreSQL, build, `bash -n` on the scripts |
| `frontend-check` | `frontend/`, the migrations in `backend/internal/db/migrations` or the workflow changed | typecheck, build, `bash -n`, and every SQL query PREPAREd against the schema built from the backend's migrations in the same commit |
| `deploy-backend` | push to `main`, `backend/` changed, checks passed | build, upload, pg_dump, migrate, restart, health check, switch back on failure |
| `deploy-frontend` | push to `main`, `frontend/` changed, checks passed, backend deploy didn't fail | build, upload, install prod deps, switch, restart, health check, switch back on failure |

- The frontend deploys after the backend, so a commit that adds a migration and the queries
  that use it gets the migration in first. If the backend deploy fails, the frontend isn't
  deployed.
- A change to the migrations alone runs the frontend's SQL check, so a schema change that
  breaks a frontend query fails CI.
- Pull requests run the checks only. Forks never see the deploy secrets.
- Deploys of the same half queue instead of overlapping.
- The deploy jobs are off until the repo variable `DEPLOY_ENABLED` is `true`. `scripts/setup-ci.sh` sets it.
- **Deploy or roll back from GitHub:** Actions → CI → Run workflow, then pick the target
  (`both`, `backend` or `frontend`) and the action (`deploy` or `rollback`).
- **Roll back from the PC:** `backend/deploy/deploy.sh --rollback` or `frontend/deploy/deploy.sh --rollback`.
- The frontend's lint isn't part of the checks yet: `pnpm lint` reports 70 old errors.

## How the runner reaches the server

The VPS only accepts ssh over Tailscale, on port 2222. Each deploy job uses
`.github/actions/vps-access`, which:

1. joins the tailnet as an ephemeral node tagged `tag:ci`, using a Tailscale OAuth client
2. sets up ssh as your user with a deploy key that only works from tailnet addresses
   (`from="100.64.0.0/10,..."`) and can't forward ports or get a terminal (`restrict`)
3. checks the server against a stored host key (`StrictHostKeyChecking yes`)

Then the job runs the deploy script.

The backend needs root to install a release. The deploy doesn't use a root shell. It uses one
fixed command, `/usr/local/sbin/diana-release`, which is a copy of `backend/deploy/diana-release.sh`.
A sudoers rule lets your user run that command without a password. The helper:
- only accepts a tarball with `bin/`, `data/` and `deploy/` in it, and no links
- backs up the database first
- puts the old release back if migrations or the health check fail

The frontend only needs `systemctl restart cozynet`, which already has its own sudoers rule.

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

### 2. The backend's release helper **(PC, asks for your sudo password once)**

```sh
backend/deploy/deploy.sh --install-helper
```

Run it again whenever `backend/deploy/diana-release.sh` changes. CI doesn't update the helper;
only you can, because it runs as root.

### 3. GitHub secrets and variables **(PC, once)**

```sh
scripts/setup-ci.sh      # or: make setup-ci
```

It:
- creates the `production` environment, limited to `main`
- makes a deploy key (`github-actions-diana`) and adds it to `~/.ssh/authorized_keys` on the VPS,
  removing any older `github-actions-diana` or `github-actions-cozynet` key
- stores the host key and address
- asks for the Tailscale client ID and secret
- copies `CDN_URL` and `TURNSTILE_SITE_KEY` from `frontend/.env.production.local`
- turns deploys on

Running it again rotates the deploy key.

| Name | Kind | Where |
|---|---|---|
| `SSH_PRIVATE_KEY`, `SSH_KNOWN_HOSTS`, `TS_OAUTH_CLIENT_ID`, `TS_OAUTH_SECRET` | secret | environment `production` |
| `SSH_HOST`, `SSH_PORT`, `SSH_USER` | variable | environment `production` |
| `DEPLOY_ENABLED` | variable | repo |
| `CDN_URL`, `TURNSTILE_SITE_KEY` | variable | repo |

**Optional:** to approve each deploy by hand, go to Settings → Environments → production →
Required reviewers.

## Day to day

| What | How |
|---|---|
| Deploy | push to `main` |
| Deploy from the PC | `make deploy` (backend, then frontend), or either half's `deploy/deploy.sh` |
| Roll back | Actions → CI → Run workflow → `rollback`, or `<half>/deploy/deploy.sh --rollback` |
| What's live (backend) | `backend/deploy/deploy.sh --status` |
| Turn deploys off | `gh variable set DEPLOY_ENABLED --body false` |
| Rotate the deploy key | `scripts/setup-ci.sh` again |
| Revoke the deploy key | delete its `github-actions-diana` line from `~/.ssh/authorized_keys` on the VPS |
| Database backup from a deploy | `/var/backups/diana/aime-<time>.dump`, next to the nightly ones |

## Troubleshooting

| Symptom | Cause |
|---|---|
| Deploy jobs skipped | `DEPLOY_ENABLED` isn't `true`, the run wasn't on `main`, or that half didn't change |
| Frontend deploy skipped after a backend change | the backend check or deploy failed |
| Tailscale step fails | OAuth client is missing the Auth Keys write scope or `tag:ci`, or `tag:ci` has no `tagOwners` entry |
| ssh times out | the policy doesn't let `tag:ci` reach the VPS on tcp:2222 |
| `Host key verification failed` | the VPS's host key changed; run `scripts/setup-ci.sh` again |
| `sudo: a password is required` (backend) | the helper or its sudoers rule is missing: `backend/deploy/deploy.sh --install-helper` |
| `sudo: a password is required` (frontend) | `/etc/sudoers.d/cozynet` is missing the `systemctl restart cozynet` rule |
| `backup failed, nothing changed` | `diana-backup.service` failed: `journalctl -u diana-backup` on the VPS |
