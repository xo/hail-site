# D11. The site documents one commit of hail, at hail.xoxo.sh

Status: Proposed.

Proposed on 2026-12-11. The maintainer said on 2026-12-11 that the site is
at `https://hail.xoxo.sh`, and that another session sets up its hosting.
`astro.config.mjs` takes the address from `SITE_URL`, with
`https://hail.xoxo.sh` when it is not set.

hail has no release yet. The site documents one commit of hail, which
`recordings/hail-version` names as a Go pseudo-version. The recorder, the
generator of the reference and the browser build all install that commit.
When hail makes a release, the file names the release.

hail made its first release, v0.1.0, on 2026-12-12. The maintainer moved
the file to that release on the same day.

## Why

Every recording, every reference page and the live terminal show the same
hail. A change of the file moves all of them in one commit.

## Costs

A feature of hail shows on the site only after the file moves to a commit
that holds it, and the recordings, the reference and the browser build are
made again.
