# D1. Every xo repository is set up for coding agents the same way

Status: Decided.

This repository follows the setup of every `xo` repository, as usql's site
and hail do:

- `AGENTS.md` holds the rules that an agent can break without noticing.
  `CLAUDE.md` holds one line, `@AGENTS.md`, so that every agent reads the
  same rules.
- The root holds four documents: `README.md`, `AGENTS.md`, `CLAUDE.md` and
  `CONTRIBUTING.md`. Every other document goes under `docs/`.
- The skills `simple-english` and `go-pedantry` are copied into
  `.agents/skills/` and `.claude/skills/`.
- An agent stages changes for review, and commits and pushes only when a
  maintainer says so.

`internal/repo` tests these rules.
