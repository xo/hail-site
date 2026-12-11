# hail-site backlog

This file records the planned work for the site. Each item names the files it
touches, so that the work can start without finding the context again.

## How to refer to an item

Every item has an identifier of the form `W` followed by a number. Three rules
govern it:

1. Identifiers are append only. A new item takes the next unused number.
2. An identifier is never reused.
3. An identifier is never renumbered.

An item that is finished or abandoned keeps its heading and gains a status in
that heading, as in `## W1. Publish the site at hail.xoxo.sh: Done`. The
statuses in use are `Done`, `Dropped` and `Superseded by Wn`. A heading with no
status is open.

These numbers are separate from the `W` numbers of hail. A reference to an
item of hail names the repository, as in "hail's W124".

## W1. Publish the site at hail.xoxo.sh

GitHub Pages serves `xo/hail-site` at `hail.xoxo.sh`. On 2026-12-11 it built
from the branch `main`, which serves the source files and not the site.
`.github/workflows/site.yml` builds `dist/`, after `bash scripts/web.sh`
writes `public/try/`, and publishes it (D11). A maintainer must:

1. Set the source of GitHub Pages to "GitHub Actions".
2. Set the variable `PAGES_ENABLED` of the repository to `true`.
3. Turn on "Enforce HTTPS" once the certificate of `hail.xoxo.sh` exists.

GitHub Pages serves `.wasm` as `application/wasm`, compresses with gzip, and
returns the status 404 with `404.html`.

## W2. A logo for hail

hail has no logo yet. The site has a placeholder favicon, `public/favicon.svg`,
and the title "hail" in text. When the logo exists, add it to `src/assets/`,
name it in `astro.config.mjs` and in the hero of `src/content/docs/index.md`,
and give the accent of `src/styles/site.css` its color.

## W3. A browser test of the live terminal

`test/` checks the recordings in Chrome. Add a test that opens `/start/try/`,
presses the button, waits for `window.hailTerminal.state` to be `running`,
types a pipeline of applets, and reads the screen from
`window.hailTerminal.term`.

## W4. chroot, cmp and diff in the browser build

`applets/chroot`, `applets/cmp` and `applets/diff` of hail call `os.SameFile`,
which the `os` package of TinyGo lacks for js/wasm. `scripts/web.sh` leaves
them out. The fix is in hail: a file behind `//go:build tinygo` that compares
the device and the inode, or the files of the browser, and a TinyGo build of
`-target wasm -tags applets` in its CI. Then remove `skip` from
`scripts/web.sh`.

## W5. jobs names the command of a DEBUG trap

At the hail of 0cac5d2, an interactive shell with a DEBUG trap names the last
command of the trap in `jobs` and in the line of Ctrl-Z, in place of the
command of the job. bash names the command of the job. `commandText1` in
`interp/command.go` of hail reads `s.curSimple`, which the trap changes and
does not restore. The recording `jobs` leaves out the title script of the
recorder until hail is fixed. The fix is in hail. Then remove the
`config.yaml` of `recordings/jobs.yml`.

## W6. Full-screen applets in the browser build

In the browser build of hail, `nano` stops with "the standard output is not a
terminal". The page gives the shell a terminal, but an applet does not see
its output as one. The fix is in hail. Then `start/try` can say that `nano`
and `less` run there, and `src/scripts/terminal.ts` can put a file to edit in
the session.

## W7. More recordings

Record completion with bash-completion, `bind -x`, Ctrl-X Ctrl-E, history
expansion, a prompt with `PROMPT_COMMAND`, and hail on Windows in the VM of
hail. Each needs a script in `recordings/` and a page that shows it.

## W8. Make the recordings and the reference again for each move of hail

When `recordings/hail-version` moves, run `bash scripts/record.sh -all`,
`go run ./cmd/gen` and `bash scripts/web.sh`, and read each recording. A test
could fail when a recording was made with another version than the file
names.
