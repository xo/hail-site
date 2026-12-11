# hail-site

The site of [hail](https://github.com/xo/hail), the bash shell in pure Go, at
[hail.xoxo.sh](https://hail.xoxo.sh).

<div align="center">
  <a href="https://hail.xoxo.sh" title="hail.xoxo.sh">hail.xoxo.sh</a> |
  <a href="#run-it" title="Run it">Run it</a> |
  <a href="#check-a-change" title="Check a change">Check a change</a> |
  <a href="#layout" title="Layout">Layout</a>
</div>

<br/>

[![Site Build][site-ci-status]][site-ci]
[![Discord Discussion][discord-status]][discord]

The site is static. [Astro](https://astro.build) and
[Starlight](https://starlight.astro.build) build it. The pages are Markdown
files in this repository. People edit them in the browser at
`https://hail.xoxo.sh/admin/`, which is [Sveltia CMS](https://sveltiacms.app).
Suggest a change in the discussions of `xo/hail` (D10).

The site shows hail with terminal recordings that play in the page, a
reference made from hail itself, and a live hail in the browser, built for
WebAssembly with its applets. Each page is also Markdown for agents, and
`/llms.txt` lists the pages.

## Run it

You need Node.js 22.23.4 or later, pnpm 12.26.0, Go and TinyGo. The build
runs Go to color the code blocks with transit, and the live terminal needs a
build of hail by TinyGo. The recordings also need CMake, Zig and a C
compiler. The site uses pnpm only, and npm refuses to install it.

```bash
pnpm install
bash scripts/web.sh
pnpm run dev
```

The site is at `http://localhost:4321/`, and the editor is at
`http://localhost:4321/admin/`. Choose "Work with Local Repository" in the
editor to edit the files of your checkout. `pnpm run build` writes the site to
`dist/`.

## Check a change

```bash
bash scripts/precommit.sh
```

Read the last line for the verdict.

## Layout

| Path                                             | What it holds                                                              |
| ------------------------------------------------ | -------------------------------------------------------------------------- |
| `src/content/docs/`                              | the pages, one Markdown file each                                          |
| `src/content/docs/reference/`                    | the reference, which `cmd/gen` makes from hail                             |
| `src/lib/`                                       | the Markdown plugins, and the twins for agents                             |
| `src/pages/`                                     | `llms.txt`, `llms-full.txt`, `robots.txt` and the twin of each page        |
| `src/scripts/`, `src/components/`, `src/styles/` | the player of the recordings, the live terminal, and the look of the site  |
| `cms/`                                           | the web editor. `scripts/prepare.mjs` makes `/admin/` from it              |
| `recordings/`                                    | the scripts of the terminal recordings, and the version of hail            |
| `public/casts/`                                  | the recordings and their text, which `cmd/record` makes from the scripts   |
| `public/try/`                                    | the browser build of hail, which `scripts/web.sh` makes, and git ignores   |
| `cmd/record/`, `cmd/gen/`                        | the Go programs that make the recordings and the reference                 |
| `docs/`                                          | the plan, the backlog, the decisions, and how to write, record and publish |

Read `AGENTS.md` and `CONTRIBUTING.md` before you change anything.

[site-ci]: https://github.com/xo/hail-site/actions/workflows/site.yml "Site Build"
[site-ci-status]: https://github.com/xo/hail-site/actions/workflows/site.yml/badge.svg "Site Build"
[discord]: https://discord.gg/WDWAgXwJqN "Discord Discussion"
[discord-status]: https://img.shields.io/discord/829150509658013727.svg?label=Discord&logo=Discord&colorB=7289da&style=flat-square "Discord Discussion"
