# Recording

A recording is an asciicast v2 file in `public/casts/`. `cmd/record` makes it
from the script of the same name in `recordings/`, with a text file beside it
that holds the last screen (D13). Never edit a recording by hand, and never
record one with another program (D5). A file of `public/downloads/` is also
made by `cmd/record`, from the `downloads` of a script.

## Make a recording

You need Go, CMake, Zig and a C compiler. The recorder writes the output to a
terminal of libghostty-vt, the terminal of Ghostty as a library, through the
Go module `go.mitchellh.com/libghostty`. `scripts/record.sh` does three
things before it runs the recorder:

1. It builds libghostty-vt the first time, from the version that `go.mod`
   pins, into `~/.cache/hail-site/libghostty/`.
2. It installs the hail of `recordings/hail-version`, with every applet, into
   `~/.cache/hail-site/hail/<version>/`, and puts it first on the `PATH`.
3. It runs the recorder under a limit of 4 GB of memory and 512 tasks, when
   `systemd-run` is there.

`recordings/hail-version` holds a version of hail, as `hail --version`
prints it after `hail, version `: a release, such as `v0.1.0`, or a Go
pseudo-version of a commit. The recorder runs
`hail --version` before it records. If the version is not the one in the
file, the recorder stops and names both versions. The recorder writes the
version into the header of each recording, in `hail_version`. A test of
`internal/repo` fails when a recording names another version than the file.

Run the script, by its name, in the repository root:

```bash
bash scripts/record.sh tour
```

`bash scripts/record.sh -all` makes every recording again. `go run
./cmd/record` alone stops with an error, because the terminal of
libghostty-vt is only in a build with the build tag `ghostty`. For a new
version of hail, do these steps:

1. Write its version to `recordings/hail-version`.
2. Run `bash scripts/record.sh -all`, `go run ./cmd/gen`,
   `bash scripts/web.sh` and `bash scripts/measure.sh`.
3. Read the sizes and the start times of
   `src/content/docs/project/comparison.md`. If a project of
   `src/data/projects.json` has a new version, change it there and in
   `scripts/measure.sh` first.
4. Read each file of `public/casts/*.txt`, and review the changes before you
   stage them.

## Write a script

```yaml
# What the recording shows, and the page that shows it.
title: hail runs bash scripts
size: 100x24
files:
  report.sh: |
    #!/usr/bin/env hail
    printf '%s\n' "$BASH_VERSION"
setup:
  - chmod +x report.sh
steps:
  - type: ./report.sh
  - wait: "$ "
  - sleep: 1.5s
downloads:
  - report.sh
```

| Key         | What it does                                                                                                                                        |
| ----------- | --------------------------------------------------------------------------------------------------------------------------------------------------- |
| `title`     | the title of the recording                                                                                                                          |
| `size`      | the size of the terminal, as `COLSxROWS`. The default is `100x26`                                                                                   |
| `needs`     | the variables of the environment that the script needs                                                                                              |
| `files`     | files to write into the home directory before the recording. `${NAME}` is the value of the variable `NAME` of `needs`. Any other `$` stays as it is |
| `setup`     | commands to run with `sh -c` before the recording. They are not recorded                                                                            |
| `steps`     | what to type, in order                                                                                                                              |
| `downloads` | files of the home directory to copy to `public/downloads/<name>/` after `setup`. The page of the recording links to them                            |

Each step has one key:

| Step           | What it does                                                                                                                                |
| -------------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| `type: TEXT`   | types the text, then Enter                                                                                                                  |
| `keys: TEXT`   | types the text with no Enter. The text is read as a Go string, so `\t` is Tab, `\x1b` is Escape, `\x10` is Ctrl-P and `\\` is one backslash |
| `wait: TEXT`   | waits until the terminal shows the text, for up to 20 seconds                                                                               |
| `sleep: 1.5s`  | waits, so that the reader can read                                                                                                          |
| `secret: NAME` | types the value of the variable `NAME` of `needs`, then Enter, at a prompt that does not show it                                            |

Wait for the prompt, `"$ "`, after each command, and end the script at the
prompt. A command in YAML that holds `: ` or starts with a quote must be in
single quotes, with each `'` written as `''`.

## What the recorder does

1. It makes a new temporary directory, and uses it as the home directory and
   the working directory. No configuration or history of yours reaches the
   recording.
2. It writes `files`, and runs `setup`.
3. It writes `.config/hail/title.sh`, which sets the title of the window to
   the command that runs, and to `hail` at the prompt, with
   `PROMPT_COMMAND` and a DEBUG trap. When the script gives no
   `.config/hail/config.yaml`, it writes one with the prompt `$ ` that
   sources `title.sh`. A script that gives its own `config.yaml` adds
   `title.sh` to its `source`, or leaves it out.
4. It copies each file of `downloads` out of the home directory, before the
   recording changes it.
5. It starts `hail` in a pseudo-terminal of `size`, with
   `TERM=xterm-256color`. Only `PATH` comes from your environment.
6. It writes the output to a terminal of libghostty-vt, which answers the
   questions of the programs as Ghostty does. A cell of the terminal is 9 by
   19 pixels, so a program such as the image viewer iv finds that the
   terminal draws Kitty images.
7. It types each step at a fixed speed, and records what the terminal shows.
8. It stops when the recording shows the value of a variable of `needs`, and
   writes `public/casts/<name>.cast` and `public/casts/<name>.txt` when it
   does not.

## Images

No terminal of a browser draws Kitty images, ghostty-web included. So the
recorder puts each image that the output shows in a sequence of its own:
`ESC ] 5379 ; image ; WIDTH ; HEIGHT ; PNG BEL`, where `PNG` is the image as
base64. The header of the recording holds the size of a cell, in `cell`. The
player draws the image over the terminal at the cursor. No recording of hail
has an image yet.

The player shortens every pause to 2 seconds at most.

## Show a recording

Add the directive to the page, on a line of its own:

```md
::cast[What the recording shows]{name="tour"}
```

The build stops when the recording or its text does not exist.

`src/scripts/cast.ts` plays the recording in a terminal of ghostty-web (D8).
The terminal is in a window, whose bar shows the title that the output sets.
The figure shows the last frame, dimmed, until a reader presses play. A
directive with `poster="0:12"` shows the frame at that time instead. Under
the caption, the figure holds the text of the last screen in a closed
`<details>`, and a link to each file of `downloads`. After a new recording,
or a change to the player, run the browser test that
[CONTRIBUTING.md](../CONTRIBUTING.md) describes. It plays every recording of
every page.
