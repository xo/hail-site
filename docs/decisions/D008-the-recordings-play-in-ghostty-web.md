# D8. The recordings play in ghostty-web

Status: Proposed. Amends D5.

Proposed on 2026-12-11, after usql's D8. The site plays its recordings in a
small player of its own, `src/scripts/cast.ts`, which draws the terminal with
ghostty-web. ghostty-web is the terminal of Ghostty built to WebAssembly,
with the API of xterm.js. The maintainer asked on 2026-12-11 for ghostty-web
in the live terminal too (D14).

## Why

ghostty-web is the terminal of the browser build of hail. It reads the
escape codes of hail as Ghostty does, so a recording looks as it does in a
terminal. The player keeps the screen in a buffer that the browser test in
`test/` reads.

## How

Vite bundles ghostty-web from `node_modules`. A page loads the bundle only
when it has a recording or a live terminal, and nothing comes from another
host (D6).

## Costs

The terminal is a canvas, so its text is not in the HTML. D13 puts the text
of each recording in the page.
