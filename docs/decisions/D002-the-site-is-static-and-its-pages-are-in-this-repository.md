# D2. The site is static, and its pages are in this repository

Status: Proposed.

Proposed on 2026-12-11, after usql's site, which the maintainer asked this
site to follow. The site is a folder of static files, `dist/`, that any web
server can serve. Its pages are Markdown files in this repository, and not
in the repository of hail.

## Why

The site holds recordings, the browser build of hail and pages for agents,
which do not belong in the repository of the program. A static site needs
no server of its own, and every page is a file that a person or an agent
can read in git.

## Costs

A page about a feature of hail changes in a commit here, apart from the
commit of hail that adds the feature.
