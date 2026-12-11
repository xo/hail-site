# D3. Astro and Starlight build the site

Status: Proposed.

Proposed on 2026-12-11. Astro and its theme for documentation, Starlight,
build the site, as they build usql's site and chromedp's site. The Markdown
of the pages goes through Satteri. Sveltia CMS gives a web editor at
`/admin/`, which saves each change as a commit.

## Why

The three sites share their code: the player of the recordings, the plugins
of the directives, the colors of transit and the pages for agents. A fix in
one site moves to the others.

## Costs

Starlight changes its configuration between releases. A new release of it
can need a change of `astro.config.mjs`.
