---
title: Jump to a directory with z
description: The builtin z of hail goes to a directory that you use often, from a part of its name.
sidebar:
  order: 3
---

`z` goes to a directory that you used before, from a part of its name. It is a builtin of hail, and works as the script [z.sh](https://github.com/rupa/z) does in bash. It is off by default.

::cast[After two folders were used, z con goes to ~/work/website/content, z work api goes to ~/work/server/api, and z website goes back.]{name="z"}

## Turn z on

Add this line to `~/.config/hail/config.yaml`, and start hail again:

```yaml
z: true
```

`shopt -s hailz` turns `z` on in the shell that runs, and `shopt -u hailz` turns it off.

hail then records the working directory at each prompt. So `z` knows a directory only after you used it once.

## Use z

```bash
z foo        # go to the best directory that matches foo
z foo bar    # go to the best directory that matches foo, and then bar
z -l foo     # list the directories that match foo, with their ranks
z -e foo     # print the best match, and stay
z -r foo     # rank by how often you used a directory
z -t foo     # rank by how recently you used a directory
z -c foo     # match only below the working directory
z -x         # remove the working directory from the list
```

Each word is a regular expression, and the words must match in their order. The best match is the directory that you used most often and most recently. Without a word, `z` lists all the directories. Tab completes a word to a directory that `z` knows.

`help z` shows the options in the shell. `z -l` writes the list to the standard error, as z.sh does.

## Where z keeps its list

The list is in the file `z` of the state directory of hail, beside the history:

| System | File |
| --- | --- |
| Linux, FreeBSD, NetBSD and OpenBSD | `$XDG_STATE_HOME/hail/z`, which is `~/.local/state/hail/z` when `XDG_STATE_HOME` is not set |
| macOS | `~/Library/Application Support/hail/z` |
| Windows | `%LOCALAPPDATA%\hail\z` |

hail v0.3.1 and older versions kept the list in `~/.z`.

## Move from z.sh

The file has the format of z.sh. To take the list of z.sh to hail on Linux, copy it:

```bash
mkdir -p ~/.local/state/hail
cp ~/.z ~/.local/state/hail/z
```

To share one list between hail and bash, set `_Z_DATA` to the file of z.sh in `config.yaml`:

```yaml
env:
  _Z_DATA: /home/you/.z
```

`env` exports the variable to the programs that hail starts too, and z.sh in bash reads the same one.

hail reads these variables of z.sh:

| Variable | What it does |
| --- | --- |
| `_Z_DATA` | the file of the list, in place of the file above |
| `_Z_MAX_SCORE` | the sum of the ranks at which old directories lose rank. The default is 9000 |
| `_Z_EXCLUDE_DIRS` | an array of directories that `z` does not record |
| `_Z_OWNER` | the user who owns the file, for a shell that runs with sudo |
| `_Z_NO_RESOLVE_SYMLINKS` | when it is set, `z` records the path with its symbolic links |
| `_Z_NO_PROMPT_COMMAND` | when it is set, `z` records nothing |

`env` in `config.yaml` sets each of them but `_Z_EXCLUDE_DIRS`. That one is an array, so set it in a script that `source` names:

```bash
_Z_EXCLUDE_DIRS=("$HOME/tmp" /mnt)
```

z.sh takes another name for the command from `_Z_CMD`. In hail the name is always `z`, and an alias gives it another one. Read [Configuration](/guides/configuration/) for the rest of the file.
