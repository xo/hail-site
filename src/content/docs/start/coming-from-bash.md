---
title: Coming from bash
description: What is the same in hail as in bash 5.3, what differs, and how to try your bash setup.
sidebar:
  order: 4
---

hail follows GNU bash 5.3. A script that runs in bash 5.3 gives the same output, the same errors and the same exit status in hail, except where this page or [Compatibility](/project/compatibility/) says otherwise.

## What is the same

- The language: functions, arrays and associative arrays, `[[ ]]`, `(( ))`, process substitution, here-documents, `coproc`, traps, `set -e` and the other options of `set` and `shopt`.
- The builtins of bash. The [builtins reference](/reference/builtins/) lists them.
- The command line of bash: `-c`, `-n`, `-x`, `-i`, `-l`, `--norc`, `--posix` and the others.
- The prompt escapes, `PROMPT_COMMAND`, `PS0`, history expansion, inputrc and `bind`.

## What differs

- Under its own name, hail reads no bash startup file. It reads `config.yaml` for an interactive shell, and nothing for a script. Read [Configuration](/guides/configuration/).
- The text of `help` is short, and is hail's own, because the texts of bash are under the GPL.
- hail does not support `-D` and `--dump-po-strings`, and ends with status 2 when it gets one of them.
- A few functions of readline are not in hail, such as `shell-expand-line` and `magic-space`.
- On Windows, hail runs natively. Read [Windows](/guides/windows/).

## Try your bash setup

To try your bash setup in hail, source it at the prompt:

```sh
source ~/.bashrc
```

To make hail act as bash, with the startup files of bash, start it under the name `bash`:

```sh
exec -a bash hail
```

Read [hail as bash, sh and rbash](/guides/bash-sh-rbash/) before you make a link named `bash`.

## Tell bash from hail in a script

`$BASH_VERSION` holds the release of bash that hail follows, so a script that tests it works in hail. To know that hail runs the script, test `$HAIL_VERSION`:

```bash
if [[ -n $HAIL_VERSION ]]; then
  echo "hail $HAIL_VERSION"
fi
```
