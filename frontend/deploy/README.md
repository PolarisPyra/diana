# Deploying Cozynet

Cozynet runs on the same VPS as Diana and reads Diana's PostgreSQL database.

```
browser ─► Cloudflare (proxy, TLS) ─► nginx :443 (Origin CA cert)
                                        ├─ /        static files from current/dist
                                        └─ /api/    ─► node build/server.js on 127.0.0.1:3000
                                                         └─► PostgreSQL over the Unix socket
```

- Releases live in `/opt/cozynet/releases/<utc-time>-<sha>`. `/opt/cozynet/current` is a symlink to the live one.
- The systemd unit `cozynet.service` runs as the `cozynet` user, with secrets in `/etc/cozynet/cozynet.env`.
- nginx only accepts 443, and ufw only lets Cloudflare's IP ranges reach it. Port 80 belongs to Diana.
- Deploys are built on your machine by `deploy/deploy.sh`, uploaded, switched atomically and health-checked. If the health check fails, the script rolls back on its own.

## Before you start

Diana on the VPS must already hold the production data and be the game server cabinets talk to. Cozynet only reads and writes that database. If ARTEMiS on the old box is still taking plays, the site will show stale data.

## One-time server setup (run on the VPS)

### 1. Packages and users

```sh
sudo apt update
sudo apt install -y nginx nodejs npm
sudo npm install -g pnpm@10.18.0
node --version   # must be 22 or newer

# nginx's default site listens on :80, which Diana owns
sudo rm -f /etc/nginx/sites-enabled/default

sudo useradd --system --home /nonexistent --shell /usr/sbin/nologin cozynet
sudo install -d -o "$USER" -g cozynet -m 750 /opt/cozynet /opt/cozynet/releases
sudo install -d -o root -g cozynet -m 750 /etc/cozynet
```

### 2. Let the deploy user restart the service

```sh
echo "$USER ALL=(root) NOPASSWD: /usr/bin/systemctl restart cozynet, /usr/bin/systemctl status cozynet, /usr/bin/journalctl -u cozynet *" \
  | sudo tee /etc/sudoers.d/cozynet
sudo chmod 440 /etc/sudoers.d/cozynet && sudo visudo -c
```

### 3. Database role

Cozynet connects over the Unix socket with peer authentication, so there is no database password to manage. Look up Diana's database name and owner role in `/opt/diana/config/core.yaml` (`database.name` and `database.username`). The commands below assume `aime` for both.

```sh
sudo -u postgres psql -d aime <<'SQL'
CREATE ROLE cozynet LOGIN;
GRANT CONNECT ON DATABASE aime TO cozynet;
GRANT USAGE ON SCHEMA public TO cozynet;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO cozynet;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO cozynet;
-- tables created later by Diana's migrations
ALTER DEFAULT PRIVILEGES FOR ROLE aime IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO cozynet;
ALTER DEFAULT PRIVILEGES FOR ROLE aime IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO cozynet;
SQL

sudo -u cozynet psql -d aime -c 'select count(*) from aime_user'   # should print a number
```

Cozynet has no DDL rights. Schema changes, including the `cozynet_*` tables, come from Diana's migrations (`diana-db migrate`).

### 4. Secrets

```sh
sudo install -o root -g cozynet -m 640 /dev/null /etc/cozynet/cozynet.env
sudoedit /etc/cozynet/cozynet.env    # fill in from deploy/cozynet.env.example
```

To keep everyone logged in through the move, copy `JWT_SECRET`, `RATELIMIT_KEY` and the Turnstile keys from the old server's `.env`.

### 5. systemd

```sh
sudo cp deploy/systemd/cozynet.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable cozynet   # it starts after the first deploy creates /opt/cozynet/current
```

(Copy the `deploy/` folder to the server first, e.g. `scp -r deploy vultr:~/`.)

## Cloudflare (registrar and DNS for cozynet.app)

Do these in the Cloudflare dashboard for the `cozynet.app` zone.

1. **Origin certificate.** Go to SSL/TLS → Origin Server → Create Certificate.
   - Choose RSA, with hostnames `cozynet.app` and `*.cozynet.app` and a 15-year validity.
   - Save both parts on the server:

     ```sh
     sudo install -d -m 755 /etc/ssl/cloudflare
     sudoedit /etc/ssl/cloudflare/cozynet.app.pem   # paste the Origin Certificate
     sudoedit /etc/ssl/cloudflare/cozynet.app.key   # paste the Private Key (Cloudflare shows it only once)
     sudo chmod 600 /etc/ssl/cloudflare/cozynet.app.key
     ```

2. **Encryption mode.** Go to SSL/TLS → Overview and set **Full (strict)**. Then go to SSL/TLS → Edge Certificates and turn on **Always Use HTTPS**. Leave HSTS off in Cloudflare, because nginx already sends it.
3. **DNS records.** Change these only at cutover (see below). Both must be **Proxied** (orange cloud):

   | Type | Name | Content |
   |------|------|---------|
   | A | `cozynet.app` (`@`) | VPS public IPv4 |
   | A | `www` | VPS public IPv4 |

   Delete any AAAA records that still point at the old server.
4. **Turnstile.** Make sure the site's hostname list includes `cozynet.app`. The domain doesn't change, so nothing else is needed.

## nginx and firewall

```sh
sudo cp deploy/nginx/cozynet.conf /etc/nginx/sites-available/cozynet.conf
sudo ln -sf /etc/nginx/sites-available/cozynet.conf /etc/nginx/sites-enabled/
sudo bash deploy/update-cloudflare-ips.sh       # writes conf.d/cloudflare-realip.conf, reloads nginx, adds ufw 443 rules

# keep ssh and Diana reachable BEFORE enabling ufw
sudo ufw allow 2222/tcp comment ssh
sudo ufw allow 80/tcp comment diana
sudo ufw allow 8443/tcp comment diana
sudo ufw allow 22345/tcp comment diana
sudo ufw allow in on tailscale0
sudo ufw enable
sudo ufw status numbered
```

Refresh the Cloudflare ranges monthly:

```sh
sudo install -m 755 deploy/update-cloudflare-ips.sh /usr/local/sbin/
echo '0 4 1 * * root /usr/local/sbin/update-cloudflare-ips.sh' | sudo tee /etc/cron.d/cloudflare-ips
```

## Deploying (from your machine)

1. In the repo root, create `.env.production.local` (it is gitignored). It needs `CDN_URL` and `TURNSTILE_SITE_KEY`, which get compiled into the browser bundle.
2. Run:

   ```sh
   deploy/deploy.sh               # HOST=vultr by default (an ~/.ssh/config alias)
   deploy/deploy.sh --rollback    # back to the previous release
   ```

The script refuses to deploy with uncommitted changes. GitHub Actions runs the same script on every push to `main` once it's set up; see `docs/ci-cd.md` in the diana repo. It builds locally, uploads the release, installs production dependencies on the server, switches `current`, restarts the service and checks `/api/`. It keeps the last 5 releases.

Logs: `sudo journalctl -u cozynet -f`

## Test before switching DNS

On the VPS:

```sh
curl -sk --resolve cozynet.app:443:127.0.0.1 https://cozynet.app/ | head        # index.html
curl -sk --resolve cozynet.app:443:127.0.0.1 -o /dev/null -w '%{http_code}\n' https://cozynet.app/api/   # 401
```

From your machine, add `<VPS IP> cozynet.app` to `/etc/hosts` for a moment and log in. Expect a certificate warning, because the origin certificate is only trusted by Cloudflare. ufw blocks this unless you allow your own IP on 443 temporarily.

## Cutover

1. Deploy and test as above.
2. In Cloudflare DNS, point the `@` and `www` A records at the VPS. Proxied records switch within seconds.
3. Watch `journalctl -u cozynet -f` and nginx's `/var/log/nginx/access.log`.
4. On the old server:
   - stop the old Cozynet process;
   - close MariaDB 3306 and port 3000 to the internet;
   - remove the `make-recommendations.py` cron job, or move it.

Rollback during cutover: point DNS back at the old server, which is still intact.
