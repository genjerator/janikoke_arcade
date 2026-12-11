---
title: "How ZX Spectrum Loading Screens Worked"
slug: "how-zx-spectrum-loading-screens-worked"
description: "The striped border, the picture that painted itself in blocks, and the sound of a game arriving from cassette tape — a look at the loading ritual that inspired our homepage."
date: "2026-11-18"
author: "The Janikoke Arcade Team"
category: "Retro"
tags: ["ZX Spectrum", "History", "Design"]
image: "/static/images/blog/loading-screens.svg"
draft: false
---

If you grew up with a ZX Spectrum, you did not start a game. You *loaded* one. You
pressed play on a cassette recorder, typed `LOAD ""`, and then you waited — while
the screen border flashed in stripes and the speaker screeched the raw sound of
data arriving one bit at a time. Our homepage loading screen is a love letter to
that ritual. Here is what was actually happening.

## Data you could see and hear

The Spectrum loaded programs from ordinary audio cassette. The data was encoded as
tones, and the machine showed you that signal directly on the **border** of the
screen as it arrived. Different parts of the loading process produced different
stripe patterns:

- A steady two-colour band during the **leader tone** — the steady signal at the
  start of a block that let the Spectrum lock on before the real data began.
- A busier, flickering pattern of **red, cyan and other stripes** once the actual
  program bytes started streaming in.

The screeching from the speaker was the same signal made audible. Experienced
users could literally hear when a load was going well and when it was about to
fail.

## The picture that built itself

Many games loaded a full-screen image first, and you watched it appear piece by
piece. This was not a slideshow effect — it was a side effect of how the
Spectrum's display memory is laid out.

The screen is **256 by 192 pixels**, but the pixel data and the colour ("attribute")
data are stored separately. The pixels come in a famously non-linear order, and the
colour for each 8×8 block is stored in a separate region of memory. Because a
loading screen was often just a raw dump of those bytes streamed straight onto the
screen, you saw the image fill in that same quirky order: bands of monochrome
pixels first, then the colours snapping into their 8×8 blocks on top.

## The colour clash, embraced

That 8×8 colour grid is the source of the Spectrum's signature look. Each block
could hold only **two colours at once** — one ink, one paper — chosen from a small
fixed palette. Artists worked *with* that limitation, and when two differently
coloured objects overlapped in the same block you got the infamous "attribute
clash." Far from hiding it, a whole visual language grew up around those chunky,
high-contrast blocks. It is exactly the aesthetic we lean into across Janikoke
Arcade.

## Why we recreate it

A modern web page loads in milliseconds, so our loading screen is honest about
being decoration — it plays briefly and never holds up the real page, and it steps
aside entirely if you prefer reduced motion. But that striped, flashing moment did
something worth keeping: it built anticipation. For a few seconds, you knew
something was coming, and you could not wait to play it. That is the feeling we
want when you walk through the arcade door.
