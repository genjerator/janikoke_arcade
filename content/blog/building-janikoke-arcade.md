---
title: "Building Janikoke Arcade with Go and HTMX"
slug: "building-janikoke-arcade-with-go-and-htmx"
description: "Why we built a retro gaming portal on Go, templ, HTMX and Tailwind instead of reaching for a heavyweight JavaScript framework — and how the pieces fit together."
date: "2026-11-25"
author: "The Janikoke Arcade Team"
category: "Engineering"
tags: ["Go", "HTMX", "templ", "Web"]
image: "/static/images/blog/building-arcade.svg"
draft: false
---

Janikoke Arcade is a place to discover and play reborn 8-bit games. The portal
itself is not a game — it is a fast, friendly front door that links out to the
games, tells their stories, and grows as the collection grows. That framing
shaped every technical choice we made.

## The constraint that set the tone

We wanted the site to feel instant. A retro arcade should respond the moment you
touch it, the way a cabinet lights up the instant you drop a coin. That ruled out
shipping a large client-side framework and hydrating it before anything becomes
interactive. So we inverted the usual modern default: **render on the server, send
HTML, and add just enough JavaScript to make specific interactions feel alive.**

## The stack

- **Go** for the HTTP server. The standard library's `net/http` router now
  supports method-and-pattern matching and path wildcards like
  `/games/{slug}`, so we did not need a third-party router at all.
- **templ** for HTML. templ compiles typed Go functions into templates, so a
  typo in a field name is a compile error, not a blank space in production.
- **HTMX** for the handful of interactions that genuinely benefit — swapping the
  games grid when you pick a filter, for example — without a page reload and
  without a single line of bespoke fetch code.
- **Tailwind CSS** for styling, with a small custom theme carrying the ZX
  Spectrum palette.

No database. The game catalog is a JSON file; the blog is a folder of Markdown.
Content lives in the repository, which means a change is a commit and a deploy,
and there is no server state to back up or corrupt.

## Everything is data-driven

Adding a game never means writing a new page. A game is a record:

```json
{
  "title": "Jumping Jack",
  "slug": "jumping-jack",
  "genre": "Platform",
  "platform": "ZX Spectrum",
  "status": "available",
  "externalUrl": "https://play.janikoke.com"
}
```

One reusable template renders every game page from that record. The blog works the
same way: drop a Markdown file with some front matter into `content/blog`, and it
appears in the listing, gets its own page, a reading-time estimate and SEO tags.

## Progressive enhancement, on purpose

Every link on the site is a real link. The filter buttons on the games catalog
are ordinary anchors with query parameters; HTMX intercepts them to swap just the
grid when JavaScript is available, and they navigate normally when it is not. The
loading screen is a visual flourish layered on top of an already-rendered page —
never a gate in front of it. If you have reduced-motion enabled, it does not play
at all.

That is the whole philosophy: the fun is decoration on a foundation that works
without it.

## What comes next

The architecture is deliberately boring underneath the neon. That is what lets us
spend our energy on the games and the pixels rather than on plumbing — and it
leaves plenty of room for the collection to grow from one featured game into a
whole arcade.
