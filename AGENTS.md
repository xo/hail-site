# Rules for agents working on hail-site

This repository is the site of hail, the bash shell in pure Go, at
`https://hail.xoxo.sh`. It is a static site built with Astro and Starlight.
Its pages are Markdown files in this repository, and people edit them on the
site with Sveltia CMS. This file holds the rules that an agent can break
without noticing. The reasons are in the documents listed below.

## Standing rules

These hold in every `xo` repository, for every coding agent (D1).

1. Stage changes for review. Commit and push only when a maintainer says so.
2. Load the `simple-english` skill before you write any text that a person
   reads: a page of the site, a document, a code comment, an error message or
   a commit message. Follow it for that text.
3. Load the `go-pedantry` skill before you write or review Go code. Follow it
   where it does not conflict with a rule in this file. A rule here wins.
4. Never put a `Claude-Session:` line, or any other claude.ai session link or ID,
   in a commit message, a pull request, an issue, a release note or a comment.

`CLAUDE.md` holds one line that imports this file, so that Claude Code and
every other agent read the same rules. Edit this file, not that one.

## Which document to read

| Task                                                              | Document                                             |
| ----------------------------------------------------------------- | ---------------------------------------------------- |
| Writing or changing a page                                        | [docs/CONTENT.md](docs/CONTENT.md)                   |
| Making a terminal recording                                       | [docs/RECORDING.md](docs/RECORDING.md)               |
| Building and publishing the site, and the live terminal           | [docs/DEPLOY.md](docs/DEPLOY.md)                     |
| The plan of the pages, and the questions open for the maintainers | [docs/PLAN.md](docs/PLAN.md)                         |
| Planned work, and how to cite it                                  | [docs/BACKLOG.md](docs/BACKLOG.md)                   |
| Why something is the way it is                                    | [docs/decisions/README.md](docs/decisions/README.md) |
| Setting up, checking a change, and the agent skills               | [CONTRIBUTING.md](CONTRIBUTING.md)                   |
| What the repository is, for a person                              | [README.md](README.md)                               |

A document that is not in this table does not exist. If you find one, either
add a row for it or delete it.

Do not decide an open question on your own. The open questions are at the end
of `docs/PLAN.md`. Ask the maintainers.

## Hard rules

1. Do not edit generated files. Change the source, then make the file again:
   - `public/admin/` is made by `scripts/prepare.mjs` from `cms/`.
   - A file of `public/casts/` is made by `cmd/record` from the script of the
     same name in `recordings/`, and so is a folder of `public/downloads/`.
   - The pages of `src/content/docs/reference/` are made by `cmd/gen` from
     the hail of `recordings/hail-version` (D7).
   - The tables of the sizes and the start times in
     `src/content/docs/project/comparison.md` are made by
     `scripts/measure.sh`, between two comments. The rest of the page is
     written by hand.
   - `public/try/` is made by `scripts/web.sh`, and is not committed (D14).
   - `src/data/generated/highlight.json` is made by each build from the code
     blocks of the pages (D9), and is not committed.

2. A page is a `.md` file, never `.mdx`, so that the web editor can open it.
   A page imports no component. Anything that is more than Markdown is a
   directive, such as `::cast[...]{name="..."}` or `::terminal[...]`. A
   directive has a plugin in `src/lib/`, an editor component in
   `cms/editor.js`, and a rule in `src/lib/twins.ts` for the Markdown twin.
   Add or change all three in the same change. D4 says why.

3. A field of a page is in two places: the schema in
   `src/content.config.ts` and the editor fields in `cms/fields/page.yml` or
   `cms/collections/`. Change both in the same change. A new folder of pages
   also needs a group in `src/lib/groups.mjs` and a file in
   `cms/collections/`.

4. The pages load nothing from another host: no font, no script, no style,
   no image and no analytics. `scripts/precommit.sh` checks the built pages.
   The web editor at `/admin/` is the one exception. D6 says why.

5. Facts about hail come from hail. A list of options, builtins, styles or
   applets comes from `cmd/gen`, and a page links to the reference for it. A
   number, such as a count of tests or a size, comes from a document of hail,
   and the page names the document. Never turn a count of tests into a share
   of bash (D13).

6. Every command that a page shows must work in the hail that
   `recordings/hail-version` names. Run it before you write it. A recording is
   the best proof.

7. Run hail only inside limits of processes and memory, as rule 15 of the
   AGENTS.md of hail says. A shell can start copies of itself without end.
   `scripts/record.sh` and `cmd/gen` limit what they start. Run any other
   command that starts hail through `contrib/contain.sh` of hail, with a
   time limit.

8. A recording script never holds a password, a token or the name of a host
   of a machine. It names the variables it needs in `needs:`. The recorder
   fails when a recording shows the value of one of them. Read each new
   recording for a path of your own machine, such as a home directory.

9. Do not record with another hail than the one that the site documents.
   `scripts/record.sh` installs the hail of `recordings/hail-version`, and
   `cmd/record` stops when the hail on the `PATH` prints another version.

10. The repository root holds four documents: `README.md`, `AGENTS.md`,
    `CLAUDE.md` and `CONTRIBUTING.md`. Every other document goes under
    `docs/`. See D1.

11. Backlog identifiers are append only. Never reuse a `W` number and never
    renumber one. See the rules at the top of `docs/BACKLOG.md`.

12. The site uses pnpm only. Never run npm or npx in it, and never commit
    `package-lock.json`. Versions are exact (`saveExact` in
    `pnpm-workspace.yaml`), and `pnpm-lock.yaml` is committed. Update a
    package with `pnpm dlx npm-check-updates`, then run the local check.

13. A change that the site needs in hail goes to hail, and not into a
    workaround here. Add an item to `docs/BACKLOG.md` and tell a maintainer.

## Writing

The pages and the documents are written in plain English. Short sentences,
active voice, no semicolons, and no em dashes. State the fact rather than its
importance. Use the words of hail: an "applet" is a command that hail holds
in its own code, and a "builtin" is a builtin command of bash.

Name the project "hail" or "the hail shell". It is not Hail, the Python
library for genomics. Say so once on a page where a reader can confuse them,
and not on every page (D13).

Do not name a maintainer in a page, a document or a comment. Write "the
maintainer" for a decision that was made, with its date, and "a maintainer"
for a rule or for something still to decide.

## The local check

```bash
bash scripts/precommit.sh
```

It runs gofmt, `go vet`, `go test`, a `go vet` of `test/`, a `go vet` and a
`go test` of `highlight/`, the tests of the plugins of `src/lib/`, prettier,
`astro check`, the build, and a check of the built pages, and prints one
verdict on its last line. The build needs `public/try/`, so run
`bash scripts/web.sh` once first.

`go.mod` sits next to `node_modules`, which can hold Go files. Name the Go
packages, `./cmd/...` and `./internal/...`, and never `./...`.

`test/` is a Go module of its own, so that chromedp stays out of the root
`go.mod`. `highlight/` is a Go module of its own too, so that transit stays
out of the root `go.mod`. Run `go` commands for them with `go -C test` and
`go -C highlight`.

## Sibling repositories

| Repository               | What it holds                                                                                                                           |
| ------------------------ | --------------------------------------------------------------------------------------------------------------------------------------- |
| `xo/hail`                | The program that the site shows. `recordings/hail-version` pins its commit, and `cmd/gen`, `cmd/record` and `scripts/web.sh` install it |
| `xo/usql-site`           | The site whose stack, recorder, player and rules this site copies                                                                       |
| `chromedp/chromedp-site` | The site whose Markdown twins and `llms.txt` this site copies                                                                           |
| `xo/transit`             | The grammars and the style `onedark` that color the code blocks, which `highlight/go.mod` pins (D9)                                     |

Do not change a sibling repository from here.
