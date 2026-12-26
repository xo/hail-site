# Contributing

## Setup

You need Node.js 22.23.4 or later, pnpm 12.26.0, and Go for the build, the
local check, the recordings and `cmd/gen`. The Go version is the one that
`go.mod` names. The build runs the Go module `highlight/`, which colors the
code blocks with transit (D9). The live terminal needs TinyGo, because
`scripts/web.sh` builds hail for the browser (D14). The recordings also need
CMake, Zig and a C compiler, because `scripts/record.sh` builds libghostty-vt
for the recorder (docs/RECORDING.md).

```bash
pnpm install
bash scripts/web.sh
pnpm run dev
```

The site uses pnpm only. `package.json` names pnpm in `devEngines`, so npm
refuses to install the packages or to run a script. `pnpm-lock.yaml` is the
only lock file, and `pnpm-workspace.yaml` holds the settings of pnpm.

## Change a page

A person without write access suggests a change in the discussions of
`xo/hail` (D10).

Open the page in `src/content/docs/`, or in the editor at
`http://localhost:4321/admin/`. [docs/CONTENT.md](docs/CONTENT.md) says how
a page is written, and [docs/RECORDING.md](docs/RECORDING.md) says how to add
a terminal recording.

## Before you commit

```bash
bash scripts/precommit.sh
```

The last line says whether the change passes. The check runs gofmt,
`go vet`, `go test`, a `go vet` of `test/`, a `go vet` and a `go test` of
`highlight/`, the tests of the plugins of `src/lib/`, prettier,
`astro check`, the build, and a check of the built pages.

## The reference

The pages of `src/content/docs/reference/` come from hail (D7). When
`recordings/hail-version` moves, make them again:

```bash
go run ./cmd/gen
```

## The sizes and the start times

`src/content/docs/project/comparison.md` holds the sizes and the start times of
hail and of the projects beside it. When `recordings/hail-version` moves, or when
a project of `src/data/projects.json` has a new version, measure them again:

```bash
bash scripts/measure.sh
```

The script runs on Linux on amd64, and builds each program once. A load of the
host makes the start times longer, so run it on a quiet host.
`TestTheComparisonHasTheVersion` fails while the page has the sizes of another
hail. `docs/RECORDING.md` has all the steps for a new version of hail.

## The browser test

The recordings play in a player that draws the terminal with ghostty-web
(D8). The browser test in `test/` builds the site, serves `dist/`, and opens
each page that has a recording in a headless Chrome. For each recording, it
checks the first frame, plays the recording to its end, and seeks with the
keys of the progress bar. It reads the screen from the buffer of the
terminal. It also checks that a page loads nothing from another host, logs no
error, and follows the dark and the light theme.

The local check only vets it, because it needs Chrome. The workflow of
GitHub runs it. To run it yourself, run this in the repository root:

```bash
cd test
HAIL_SITE_BROWSER_TEST=1 go test -count=1 .
```

It skips when `HAIL_SITE_BROWSER_TEST` is not set, and when it finds no
Chrome. These variables change what it does:

| Variable                | What it does                                                     |
| ----------------------- | ---------------------------------------------------------------- |
| `HAIL_SITE_CHROME`      | the path of Chrome, when it is not on the `PATH` by a usual name |
| `HAIL_SITE_NO_BUILD`    | uses `dist/` as it is, with no `pnpm run build`                  |
| `HAIL_SITE_SCREENSHOTS` | a folder that gets a picture of the first recording of each page |

## Rules

- One commit does one thing.
- A durable choice gets a decision in `docs/decisions/`.
- Known work goes in `docs/BACKLOG.md`, with the next `W` number.
- Never commit a password, a token, or a path of your own machine.

# Agent skills

The repository carries two agent skills. A skill is a set of instructions that
a coding agent loads for a task. `simple-english` sets how prose is written,
and `go-pedantry` sets how Go is written. The standing rules in
[AGENTS.md](AGENTS.md) say when to load each.

`skills-lock.json` names the source of each skill. The `skills` command, a
package of the npm registry, writes that file, and version 1.7.0 is the one used here. It writes each
skill into two folders. Codex and the other agents read
`.agents/skills/<name>`, and Claude Code reads `.claude/skills/<name>`.

To add a skill or to update one, run this in the repository root:

```bash
pnpm dlx skills@1.7.0 add AminBlg/SimpleEnglish --skill simple-english --agent codex claude-code --copy -y
```

```bash
pnpm dlx skills@1.7.0 add oborchers/fractional-cto --skill go-pedantry --agent codex claude-code --copy -y
```

Keep `--copy`. Without it, the command writes `.claude/skills/<name>` as a
symbolic link. A Windows checkout writes a symbolic link as a text file, and
Claude Code then loads no skill and says nothing. `TestSkillsAreCopies` fails
on a link, on a missing copy, and when the two folders differ. See D1.

`.claude/settings.local.json` holds the Claude Code permissions of one person.
The root `.gitignore` ignores it.
