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

## W1. Publish the site at hail.xoxo.sh: Done

GitHub Pages serves `xo/hail-site` at `hail.xoxo.sh`. On 2026-12-11 the
maintainer set the source of GitHub Pages to "GitHub Actions" and set the
variable `PAGES_ENABLED` of the repository to `true`. The workflow
`.github/workflows/site.yml` builds `dist/`, after `bash scripts/web.sh`
writes `public/try/`, and publishes it (D11).

GitHub did not request a certificate for `hail.xoxo.sh` in the first hour.
When the custom domain was removed and set again, GitHub issued the
certificate in seconds, and "Enforce HTTPS" is on. If the certificate stops
renewing, do the same again.

GitHub Pages serves `.wasm` as `application/wasm`, compresses with gzip, and
returns the status 404 with `404.html`.

## W2. A logo for hail

hail has no logo yet. The site has a placeholder favicon, `public/favicon.svg`,
and the title "hail" in text. When the logo exists, add it to `src/assets/`,
name it in `astro.config.mjs` and in the hero of `src/content/docs/index.md`,
and give the accent of `src/styles/site.css` its color.

## W3. A browser test of the live terminal: Done

`TestTerminal` in `test/terminal_test.go` opens `/start/try/`, presses the
button, waits for `window.hailTerminal.state` to be `running`, types three
pipelines of applets, and reads the screen from `window.hailTerminal.term`.
It runs with `TestRecordings`, when `HAIL_SITE_BROWSER_TEST` is set.

## W4. chroot, cmp and diff in the browser build: Done

`applets/chroot`, `applets/cmp` and `applets/diff` of hail call `os.SameFile`,
which the `os` package of TinyGo lacks for js/wasm. `scripts/web.sh` leaves
them out.

On 2026-12-11 the fix went into hail as commit 5e99aac. It adds
`vfs.SameFile`, which compares the device and the inode, and asks
`os.SameFile` only outside the browser. The three applets call it. The job
`wasm` of the CI of hail builds the browser build with every applet. The pin
moved to hail 5495fb5 on 2026-12-11. `scripts/web.sh` builds every applet,
and `TestTerminal` runs `cmp`.

## W5. jobs names the command of a DEBUG trap: Done

At the hail of 0cac5d2, an interactive shell with a DEBUG trap names the last
command of the trap in `jobs` and in the line of Ctrl-Z, in place of the
command of the job. bash names the command of the job. `commandText1` in
`interp/command.go` of hail reads `s.curSimple`, which the trap changes and
does not restore. The recording `jobs` leaves out the title script of the
recorder until hail is fixed.

On 2026-12-11 the fix went into hail as commit b285600. `runTrap` keeps
`s.curSimple` across the action of a trap, and a case of `TestJobsCompat`
compares the text of a stopped job with bash. The pin moved to hail 5495fb5
on 2026-12-11, and the recording `jobs` uses `title.sh` of the recorder
again.

## W6. Full-screen applets in the browser build: Done

In the browser build of hail, `nano` stops with "the standard output is not a
terminal". The page gives the shell a terminal, but an applet does not see
its output as one. The fix is in hail. Then `start/try` can say that `nano`
and `less` run there, and `src/scripts/terminal.ts` can put a file to edit in
the session.

The cause: the shell gives each applet `applet.SystemHost()` in
`interp/applet.go`. Its part `Terms` asks the system about the files of the
applet. In the browser the system has no terminal, and
`applet/session_other.go` fails `OpenSession` with `errors.ErrUnsupported`.
The terminal of the browser is the console of hail, `console.Console`. hail
needs a part `Terms` that answers for the console: `IsTerminal`, `Size` and
`OpenSession`, with the keys, the resizes and a raw mode from the console.
The hosted build then gives that part to its applets.

On 2026-12-11 the fix went into hail as commit 31bb3ff (hail's W130). A
session claims the input of the console, Ctrl-C ends an applet of the
foreground, and `hail` and `sh` start a nested shell in the page. hail nano
opened, saved and closed a file in a page built from that commit. The pin
moved to hail 5495fb5 on 2026-12-11, and `TestTerminal` opens nano and
leaves it with Ctrl-X.

## W7. More recordings: Done

On 2026-12-11 the recordings `completion`, `bindx`, `edit-line`, `expansion`
and `prompt` were added to `guides/interactive-shell`. The recording of hail
on Windows is W9.

## W8. Make the recordings and the reference again for each move of hail: Done

When `recordings/hail-version` moves, run `bash scripts/record.sh -all`,
`go run ./cmd/gen`, `bash scripts/web.sh` and `bash scripts/measure.sh` (W22),
and read each recording.
`docs/RECORDING.md` holds these steps. The recorder writes the version of
hail into the header of each recording, in `hail_version`, and
`TestEveryRecordingHasTheVersion` in `internal/repo` fails when a recording
names another version than `recordings/hail-version`.

## W9. A recording of hail on Windows

Record hail in the Windows VM of hail, as `docs/VMS.md` of hail describes. The
recorder runs on Linux, in a pseudo-terminal, so the recording needs a way to
record a console of Windows, or a recording made over SSH. Show it on
`guides/windows`.

## W10. Move the site to the release v0.1.0 of hail: Done

hail made its first release, v0.1.0, on 2026-12-12. Before it, the pin was
hail 5495fb5 of 2026-12-11, which W4, W5 and W6 name. On 2026-12-12
`recordings/hail-version` moved to `v0.1.0`, and every recording, the
reference and the browser build were made again (W8).

The release adds the applets `awk`, `sed`, `icdiff`, `git-icdiff` and
`sdiff`, for 186 applets, and the builtin `z`, which `z: true` of
`config.yaml` turns on. The browser build runs the shell as the user `user`,
with the UID 1000. It has a link in `/usr/bin` for each applet, and a
terminfo entry, so that `clear`, `less` and `nano` draw the screen.
`start/try`, `start/install`, `project/status`, `guides/applets`,
`guides/configuration` and the pages that said that hail has no release
follow it. `TestTerminal` runs `awk`, `sed`, `id` and `readlink -f /bin/ls`.

## W11. A description for icdiff and git-icdiff in the reference

`cmd/gen` takes the description of an applet from the first line of its
`--help`, in the form `NAME what it does`. At hail v0.1.0, the `--help` of
`icdiff` and `git-icdiff` follows the programs of icdiff 2.0.10, and starts
with `Usage:` or `usage:`. So their rows in
`src/content/docs/reference/applets/index.md` have no text under "What it
does", and their pages have a short description. `git-icdiff --version`
also names no program that it follows. A fix goes to hail, which a
maintainer decides (AGENTS.md rule 13).

## W12. Move the site to the release v0.1.1 of hail: Done

hail made the release v0.1.1 on 2026-12-12. It changes the browser build
only. On the same day `recordings/hail-version` moved to `v0.1.1`, and every
recording, the reference and the browser build were made again (W8).

In the live terminal, a command that needs the processes or the kernel of a
real system, such as `ps`, `top` and `uptime`, stays in `/usr/bin`. It prints
that it is not available in the js/wasm build, and ends with the status 126
(hail's W139). `/dev` holds `null`, `zero`, `full`, `random` and `urandom`
(hail's W139). The page makes up a system, so `uname -a` prints `Linux`, the
host `hail` and the machine `wasm32` (hail's W140). `start/try`,
`start/install` and `project/status` follow it. `TestTerminal` runs `uname`,
`hostname`, `/dev/zero` and `ps`.

## W13. Move the site to the release v0.1.2 of hail: Done

hail made the release v0.1.2 on 2026-12-12. It gives the version of hail in
a program that embeds it (hail's W141). On the same day
`recordings/hail-version` moved to `v0.1.2`, and every recording, the
reference and the browser build were made again (W8). `start/install` and
`project/status` name it.

## W14. Move the site to the release v0.1.3 of hail: Done

hail made the release v0.1.3 on 2026-12-13. On the same day
`recordings/hail-version` moved to `v0.1.3`, and every recording, the
reference and the browser build were made again (W8). `start/install` and
`project/status` name it.

The release writes a `config.yaml` with every key commented out at the
first start, and the option `hailz` of `shopt` turns on `z` (hail's W143).
In the live terminal, the page writes `~/.config/hail/config.yaml` with
`z: true`, so `z` is on. A command that the page cannot run now prints
`hail: ps: command not available in js/wasm build` (hail's W142).
`guides/configuration` and `start/try` say so. `TestTerminal` checks the new
message of `ps`, and that `z` is on.

## W15. The release of hail in the live terminal: Done

In the live terminal, `uname -r` and `$HAIL_VERSION` printed `(devel)` on
2026-12-13, and not the release of hail. `scripts/web.sh` built hail in its
directory in the module cache. That directory holds no git data, so the
build had no version of its main module. The builds of the release of hail
come from a checkout of the tag, and give the release.

`scripts/web.sh` now writes a small module that requires hail at the
version of `recordings/hail-version`, with the main package of hail, and
builds that module with TinyGo. hail is then a dependency of the build, and
takes its version from there, as in a program that embeds it (hail's
W141). `TestTerminal` checks that `uname -r` and `$HAIL_VERSION` give the
release.

## W16. Move the site to the release v0.1.4 of hail: Done

hail made the release v0.1.4 on 2026-12-16. It updates the dependencies of
hail, and the applet `file` now follows file at commit 10b79dc6 (hail's
W144). On the same day `recordings/hail-version` moved to `v0.1.4`, and
every recording, the reference and the browser build were made again (W8).
`start/install` and `project/status` name it.

## W17. Move the site to the release v0.1.5 of hail: Done

hail made the release v0.1.5 on 2026-12-19. It reads the routing socket for
`ip` on macOS and the BSD systems, fixes the applets on macOS, the BSD
systems and Windows (hail's W149 and W150), and keeps a copy of GoAWK for
`awk` (hail's D60). It is the first release that is in the apt repository
at `apt.xoxo.sh` and the RPM repository at `rpm.xoxo.sh` (hail's D61). On
the same day `recordings/hail-version` moved to `v0.1.5`, and every
recording, the reference and the browser build were made again (W8).
`start/install` names the release, and shows how to install hail with
Homebrew, apt and dnf. The commands of apt and dnf ran in a container of
Debian 13 and of Fedora 43, and each one installed v0.1.5.

## W18. Move the site to the release v0.2.0 of hail: Done

hail made the release v0.2.0 on 2026-12-19. It adds 26 applets: `column`,
`colrm`, `look`, `rename`, `envsubst`, `sponge`, `ts`, `uuencode`,
`uudecode`, `zip`, `unzip`, `who`, `users`, `pinky`, `uptime`, `w`,
`pstree`, `lsblk`, `bzip2`, `xz`, `lzma`, `wget`, `nc`, `netcat`, `jq` and
`curl` (hail's W151 to W159, D62, D63 and D64). It also adds the module
`full` of hail, which builds hail with every applet and with `python3`,
`python` and `perl` as guests (hail's D65). The builds of the release still
hold no applets. On the same day `recordings/hail-version` moved to
`v0.2.0`, and every recording, the reference and the browser build were
made again (W8). The home page, `guides/applets` and `project/status` count
212 applets. `guides/applets` shows how to make the full build, and
`start/install` and `project/status` name the release. The command of the
full build ran in a copy of v0.2.0, and its `python3`, `perl` and `jq` ran.

## W19. Hide the cursor of the browser in the live terminal: Done

ghostty-web 0.4.0 makes the element of the terminal editable, so Firefox drew a
second cursor at the top left of the live terminal of `start/try`. The style now
hides the cursor of the browser there, as hail does in its own page.
`TestTerminal` checks it in Chrome. The player of the recordings already took the
attribute away. The same style removed the cursor in Firefox on macOS on
`usql.app`, on 2026-12-26.

## W20. A click on Pause was lost while a recording played: Done

The player made the icon of its button new for each frame. A browser sends no
click when the icon under the mouse goes away between the press and the
release, so Pause often did nothing while text was typed. The player now makes
the icon new only when its state changes. `TestRecordings` makes sure that the
icon stays.

## W21. Describe hail as a finished program, and list every applet: Done

The maintainer asked on 2026-12-26 that the pages say what hail does, and not
where the project stands, and that every applet has a page as every driver has
on dbimp.xoxo.sh. The home page has the new line about hail, its features and a
grid of applets. The menu has the applets in 12 categories. The page of each
applet has an example that `cmd/gen` runs. `project/limits` takes the place of
`project/status`. `project/comparison` shows the commands of hail beside those
of seven other projects, through the directive `::compare`.

## W22. One page for the comparison, and one for the compatibility: Done

The maintainer asked for this on 2026-12-27. `project/comparison` also has the
sizes and the start times, which were on `compare/applets`, and now has u-root
and turtle in them. `project/compatibility` holds the pages `compare/bash` and
`project/limits`. The group "Compare" is gone, and the old addresses lead to the
new pages. The page of the applet `nano` holds the guide of hail nano.

`scripts/measure.sh` builds every program and writes the two tables, so that they
follow each new version of hail. `TestTheComparisonHasTheVersion` in
`internal/repo` fails while the tables have another version than
`recordings/hail-version`.

## W23. A page for z: Done

On 2026-12-27 the maintainer did not find `z` on the site. Only a section of
`guides/configuration` described it. `guides/z` is its page now, with a
recording. The home page, `guides/interactive-shell`, `guides/configuration` and
`reference/builtins` lead to it.

`guides/z` and `guides/interactive-shell` give the state directory of hail, which
D116 of hail holds.

## W24. git in the list of the home page: Done

On 2026-12-27 the maintainer asked to take `git-icdiff` out of the applets that the home
page shows, and to put `git` there when hail has the applet. hail v0.4.0 has it. On
2026-12-28 `recordings/hail-version` moved to `v0.4.0`. Every recording, the reference with
its 302 applets, the browser build and the sizes and start times come from that release.

## W25. The site for hail v0.5.0: Done

On 2027-01-01 `recordings/hail-version` moved to `v0.5.0`. Every recording, the reference with its 356 applets,
the browser build and the sizes and start times come from that release. The home page shows `rsync` and
`parallel`.
