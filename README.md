# Janikoke Arcade

A retro gaming portal with a 1980s ZX Spectrum arcade aesthetic, built as a fast,
accessible, server-rendered website. It is the **front door** to a growing
collection of reborn 8-bit games — it discovers, describes and links out to games
hosted independently. The first featured game is **Jumping Jack**.

> The portal is independent of the games it links to. Jumping Jack runs as its own
> separate application; this portal only links to it and never embeds, migrates or
> modifies it.

## Stack

| Concern            | Choice                                            |
| ------------------ | ------------------------------------------------- |
| HTTP server        | Go standard library (`net/http`, pattern routing) |
| Templates          | [templ](https://templ.guide) (typed, compiled)    |
| Dynamic bits       | [HTMX](https://htmx.org) (vendored locally)        |
| Styling            | Tailwind CSS v4 + a custom ZX Spectrum theme       |
| Content            | JSON (games) + Markdown with front matter (blog)   |
| Fonts              | Press Start 2P + VT323, self-hosted                |
| Deploy             | Docker (distroless) + Caddy reverse proxy          |

No database. All content lives in the repository, and the compiled binary embeds
every asset, so deployment is a single self-contained executable.

## Project layout

```
.
├── cmd/server/          # main entrypoint (graceful shutdown)
├── internal/
│   ├── config/          # env-driven configuration
│   ├── games/           # game model + JSON catalog loader
│   ├── blog/            # Markdown loader (front matter, drafts, reading time)
│   ├── seo/             # sitemap.xml, robots.txt, JSON-LD builders
│   ├── view/            # shared view-models (site branding, SEO meta, filters)
│   ├── handlers/        # routes, rendering, HTMX partials
│   └── middleware/      # logging, recovery, security headers
├── views/
│   ├── layouts/         # the base HTML document (.templ)
│   ├── components/      # nav, footer, cards, loader, icons (.templ)
│   └── pages/           # home, games, blog, about, contact, errors (.templ)
├── content/blog/        # Markdown articles
├── data/games.json      # the game catalog
├── static/              # css, js (htmx + app.js), images, fonts, favicon
├── embed.go             # embeds static/, content/, data/ into the binary
├── Dockerfile · docker-compose.yml · Caddyfile
└── Makefile
```

## Quick start

**Prerequisites:** Go 1.26+, Node 20+ (for the Tailwind build), and the templ CLI.

```bash
make tools      # installs the templ CLI
make deps       # npm install + go mod download
make dev        # generate templ + build CSS, then `go run`
```

Then open <http://localhost:8080>. Other handy targets:

```bash
make build      # templ generate + CSS + compiled binary at ./bin/arcade
make test       # run the Go test suite
make css-watch  # rebuild CSS on change (run alongside `make dev`)
make help       # list all targets
```

> `*_templ.go` and `static/css/app.css` are **generated** and git-ignored. Always
> run `make generate` and `make css` (or just `make build`) after a fresh clone —
> a plain `go build` without them will not compile.

## Configuration

All settings come from environment variables with safe defaults — see
[`.env.example`](.env.example). Copy it to `.env` and edit. Highlights:

- `SITE_URL` — canonical origin for SEO (canonical links, sitemap, Open Graph).
- `JUMPING_JACK_URL` — where the external game lives (default
  `https://play.janikoke.com`). This is how the **PLAY** button is configured.
- `CONTACT_EMAIL` and `SOCIAL_*` — optional. Left blank, they are hidden rather
  than invented.

## Adding content

### A new game

No new template or handler is needed — games are data. Append an object to
[`data/games.json`](data/games.json):

```json
{
  "id": "my-game",
  "title": "My Game",
  "slug": "my-game",
  "shortDescription": "One line for cards.",
  "description": "The full description.",
  "thumbnail": "/static/images/games/my-game.svg",
  "screenshots": ["/static/images/games/my-game-1.svg"],
  "genre": "Arcade",
  "platform": "ZX Spectrum",
  "releaseYear": 1984,
  "instructions": "How to play…",
  "controls": [{ "key": "Space", "action": "Jump" }],
  "externalUrl": "https://play.example.com/my-game",
  "status": "available",
  "featured": false,
  "publishedDate": "2026-12-01"
}
```

- `status` is `available` or `coming-soon`. Coming-soon entries are clearly marked
  and have no play button.
- For playable games, set `externalUrl` (or, for the special `jumping-jack` entry,
  leave it blank and it is filled from `JUMPING_JACK_URL`).

### A new blog post

Drop a Markdown file into [`content/blog/`](content/blog/) with front matter:

```markdown
---
title: "My Article"
slug: "my-article"
description: "Shown in listings and meta tags."
date: "2026-12-01"
author: "Your Name"
category: "Engineering"
tags: ["Go", "HTMX"]
image: "/static/images/blog/my-article.svg"
draft: false
---

Your Markdown here — headings, **bold**, `code`, lists, links, images.
```

Set `draft: true` to keep a post out of the listing, sitemap and its own URL
entirely (it returns 404). Reading time is computed automatically.

## SEO & accessibility

- Per-page `<title>`, meta description, canonical URL, Open Graph and Twitter/X
  cards; JSON-LD structured data (`WebSite`, `Organization`, `VideoGame`,
  `BlogPosting`, `BreadcrumbList`); `sitemap.xml` and `robots.txt`.
- Filter pages canonicalise to `/games` to avoid thin duplicate content.
- Semantic HTML, skip link, visible focus states, keyboard-friendly navigation
  (the mobile menu is a native `<details>` element that works without JS),
  high-contrast palette, lazy-loaded non-critical images, and full
  `prefers-reduced-motion` support (the loading screen does not animate).
- Every link works without JavaScript; HTMX only enhances the games filter.

## Deployment

Both the portal and the game are deployed and operated **independently**:

- `janikoke.com` → this Go portal
- `play.janikoke.com` → the separate Jumping Jack Meteor.js app (not in this repo)

### Docker

```bash
docker build -t janikoke-arcade:latest .
docker run --rm -p 8080:8080 --env-file .env janikoke-arcade:latest
```

The multi-stage build compiles the CSS (Node), builds the Go binary with templ,
and ships a distroless, non-root image containing only the static binary.

### With Caddy (automatic HTTPS)

```bash
cp .env.example .env   # edit SITE_URL etc.
docker compose --profile proxy up -d
```

[`Caddyfile`](Caddyfile) fronts the portal and shows (commented) how to route
`play.janikoke.com` to the independent game upstream. A `/healthz` endpoint is
available for external monitors.

## License / content notes

Placeholder artwork is generated pixel-art SVG. Contact and social details are not
included by default — configure your own. The suggested blog articles ship as
genuine development write-ups, not fabricated filler.
