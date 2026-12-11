# Deploy

The site is the folder `dist/` that `pnpm run build` makes. It is plain files,
and any static host serves it. Another session sets up the host at
`hail.xoxo.sh` (D11, W1).

## The build

```bash
pnpm install --frozen-lockfile
bash scripts/web.sh
pnpm run build
```

`scripts/web.sh` writes the browser build of hail to `public/try/` (D14). It
needs Go and TinyGo, and builds the hail of `recordings/hail-version` once,
into `~/.cache/hail-site/web/<version>/`. The build of the site stops when
`public/try/` lacks a file.

`pnpm run build` runs `scripts/prepare.mjs`, which makes `public/admin/` and
the colors of the code blocks (D9), then `astro build`. The colors come from
the Go module `highlight/`, so the build needs Go. These variables change it:

| Variable       | What it sets                                                                | Default                                  |
| -------------- | --------------------------------------------------------------------------- | ---------------------------------------- |
| `SITE_URL`     | the address of the site, for the sitemap, the structured data and the links | `https://hail.xoxo.sh`                   |
| `CMS_AUTH_URL` | the service that signs an editor in to GitHub                               | none, so an editor signs in with a token |

## What the server must do

- Serve `.wasm` as `application/wasm`. A browser compiles the browser build
  of hail while it downloads it only with that type.
- Serve `.md` as `text/markdown; charset=utf-8` and `.txt` as
  `text/plain; charset=utf-8`, for the twins and `llms.txt` (D12).
- Return the status 404 with `404.html` for an address that does not exist.
- Compress `main.wasm`, with gzip or brotli. It is 15 MB, and 4.9 MB with
  gzip.

The live terminal needs no cross-origin isolation, because the worker uses
no `SharedArrayBuffer`.

## GitHub Pages

`.github/workflows/site.yml` installs TinyGo, runs `scripts/web.sh` and
`scripts/precommit.sh` for every push and pull request, and runs the browser
test. On `main`, it then publishes `dist/` to GitHub Pages, when the variable
`PAGES_ENABLED` of the repository is `true`. GitHub Pages must take its
source from "GitHub Actions" before a maintainer sets the variable (W1).
A Pages build from the branch serves the source files, and not the site.
`CNAME` and `public/CNAME` hold `hail.xoxo.sh`.

## The editor

The editor is served at `/admin/`. A save is a commit to `main`, which starts
the deploy, so the site shows the change a few minutes later.

An editor signs in with a GitHub token that can write to `xo/hail-site`: a
fine-grained token with "Contents: read and write" for that repository.
