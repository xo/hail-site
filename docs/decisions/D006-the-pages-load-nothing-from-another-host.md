# D6. The pages load nothing from another host

Status: Proposed.

Proposed on 2026-12-11, after usql's D6. The pages load no font, script,
style, image or analytics from another host. Every file comes from the site.
`scripts/precommit.sh` checks the built pages. The web editor at `/admin/` is
the one exception, for what Sveltia CMS loads that is not copied here.

## Why

A reader's browser tells no other host which page they read. The site works
when a CDN is down, and a page looks the same in a year.

## Costs

The site bundles ghostty-web from `node_modules`. The browser page of hail,
in `web/static/` of its repository, loads ghostty-web from a CDN. The live
terminal of this site does not copy that page. It has its own script (D14).
