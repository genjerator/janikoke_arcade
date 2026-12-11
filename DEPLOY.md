# Deploying the Janikoke Arcade portal (janikoke.com)

The portal is a single Go binary (no database). The Docker image builds Tailwind CSS,
generates templ code, and compiles the binary — `games.json`, cover images, blog content and
CSS are all **embedded** at build time. In production it listens on `127.0.0.1` only and a
**Cloudflare Tunnel** (`cloudflared` on the server) forwards `janikoke.com` to it over HTTPS.

Games are **separate deployments** on their own subdomains (`cabal.janikoke.com`,
`majskihrobak.janikoke.com`); the portal only links to them. See `commando-siege/DEPLOY.md`
for the Cabal game.

## Automated: push to deploy (GitHub Actions)

`.github/workflows/ci-cd.yml` runs on push to `main`/`master`:

1. **check** — `templ generate`, `gofmt` check, `go vet`, `go test` (runs on PRs too).
2. **build** — builds the image and pushes `:<sha>` and `:latest` to GHCR.
3. **deploy** — copies `docker-compose.prod.yml` to the VPS, pins `APP_IMAGE=<sha image>` in
   `.env`, pulls, `up -d`, polls `/healthz`, and prunes old images (rolls back by failing if
   the health check doesn't pass).

### One-time setup

**On GitHub** — this isn't a git repo yet. Create it and push:
```bash
cd arcade8b
git init && git add -A && git commit -m "Initial import"
gh repo create genjerator/arcade8b --private --source=. --push
```
> The image name is derived from the repo (`ghcr.io/<owner>/<repo>`), so it works whatever you
> name it. If you pick a different name, update the fallback `image:` in
> `docker-compose.prod.yml` (only matters for manual runs; CI always writes the exact one).

**GitHub Actions secrets** (Settings → Secrets and variables → Actions):

| Secret | Required | Purpose |
|---|---|---|
| `VPS_HOST` | yes | SSH target |
| `VPS_USER` | yes | SSH user (must run docker) |
| `VPS_SSH_KEY` | yes | private key for that user |
| `VPS_PORT` | no | SSH port (default 22) |
| `VPS_APP_DIR` | no | app dir (default `/opt/janikoke-arcade`) |
| `GITHUB_TOKEN` | automatic | GHCR push (build) and pull (deploy) |

**On the VPS**, in the app dir (default `/opt/janikoke-arcade`):
```bash
cp .env.production.example .env   # edit SITE_URL, APP_PORT, APP_IMAGE
```
Then add the Cloudflare Tunnel ingress (see below) and push to `main` — the workflow deploys.

## Manual deploy (no CI)

On the server, in the app dir with `docker-compose.prod.yml` + `.env`:
```bash
# build locally and load, or pull a CI-built image:
docker build -t ghcr.io/genjerator/arcade8b:latest /path/to/arcade8b   # optional local build
docker compose -f docker-compose.prod.yml up -d --remove-orphans
curl -fsS http://localhost:${APP_PORT:-8080}/healthz   # -> ok
```

## Cloudflare Tunnel ingress

Add the portal hostname to your `cloudflared` config (next to the games):
```yaml
ingress:
  - hostname: janikoke.com
    service: http://localhost:8080          # this portal (APP_PORT)
  - hostname: cabal.janikoke.com
    service: http://localhost:3301          # Cabal game
  - hostname: majskihrobak.janikoke.com
    service: http://localhost:3300          # Jumping Jack
  - service: http_status:404
```
```bash
cloudflared tunnel route dns <TUNNEL_NAME> janikoke.com
# restart cloudflared
```

## Operations

- Status / logs: `docker compose -f docker-compose.prod.yml ps` / `logs -f portal`
- Rollback: set `APP_IMAGE` in `.env` to an older `:<sha>` tag, then `up -d` (or re-run an
  older workflow).
- The old `Caddyfile` and the `caddy` profile in `docker-compose.yml` are **not used** with
  Cloudflare Tunnels — ignore them.
