# D14. A page runs the browser build of hail, with its applets

Status: Proposed. Amended by D15.

Proposed on 2026-12-11. The maintainer asked on 2026-12-11 for a live,
interactive hail on the site: the full WebAssembly build with the applets,
in ghostty-web. The page `start/try` holds it, through the directive
`::terminal`.

## How

- `scripts/web.sh` builds the hail of `recordings/hail-version` with TinyGo,
  `-target wasm -no-debug -stack-size=8MB -tags noasm`, with every applet
  that builds there. Until 2026-12-26 it named the tag of each applet,
  because hail left the applets out by default. It copies the `wasm_exec.js` of that TinyGo and
  `web/static/worker.js` of that hail. It writes them to `public/try/`,
  which git ignores, from a cache under `$XDG_CACHE_HOME/hail-site/web/`.
- `src/scripts/terminal.ts` does what `web/static/page.js` of hail does,
  with the ghostty-web of the site (D6, D8). It loads nothing until the
  reader presses the button. D15 changes this: each page prefetches the
  build when it is idle.
- The build of the site stops when `public/try/` lacks a file.

## Measures

On 2026-12-11, with the hail of commit 0cac5d2:

| Build                                         |    Size |   Gzip |
| --------------------------------------------- | ------: | -----: |
| TinyGo, the shell only                        |  8.8 MB | 2.6 MB |
| TinyGo, every applet but chroot, cmp and diff | 15.0 MB | 4.9 MB |
| Go, every applet                              | 38.5 MB | 8.9 MB |

The site uses the TinyGo build. The Go build is almost twice the download.

## Costs

- `chroot`, `cmp` and `diff` call `os.SameFile`, which the `os` package of
  TinyGo lacks for js/wasm. They are left out until hail builds them (W4).
- A full-screen applet, such as `nano`, stops with "the standard output is
  not a terminal" in the browser build (W6).
- The server must serve `.wasm` as `application/wasm`. The worker needs no
  cross-origin isolation, because it uses no `SharedArrayBuffer`.
