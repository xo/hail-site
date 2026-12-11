# D9. The code has the colors of transit

Status: Proposed.

Proposed on 2026-12-11, after usql's D9. Each build colors the code blocks
of the pages with transit, the pure Go port of tree-sitter that hail uses to
color the line as you type it, in the style `onedark`, the default style of
hail. `highlight/` is a Go module of its own, which pins the transit of the
`go.mod` of hail. `scripts/prepare.mjs` runs it on the code blocks, and
writes `src/data/generated/highlight.json`, which git ignores.

It colors `bash`, `sh` and `json`. transit has no YAML grammar, so a `yaml`
block has no colors.

## Why

A block of bash on the site has the colors that hail gives the same text at
the prompt.
