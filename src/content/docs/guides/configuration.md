---
title: Configuration
description: An interactive hail reads config.yaml for the prompt, variables, options, aliases, history, colors and key bindings.
sidebar:
  order: 3
---

An interactive hail reads `config.yaml` from its configuration directory. A script that hail runs does not read it, so a script behaves the same on every machine.

::cast[hail reads config.yaml: the prompt, an alias and the style dracula.]{name="config"}

## Where the file is

| Platform | Directory |
| --- | --- |
| Linux and other Unix systems | `$XDG_CONFIG_HOME/hail`, which is `~/.config/hail` by default |
| macOS | `~/Library/Application Support/hail` |
| Windows | `%AppData%\hail` |

When the directory does not exist, the first interactive hail makes it, with a `config.yaml` in which every key is commented out and shows its default. To change a key, remove the `#` in front of it. hail does not write the file again, even after you delete it.

`--norc` turns the file off.

## What the file holds

The file holds settings, and not code. Every key is optional:

```yaml
prompt: '\u@\h:\w\$ '    # PS1
prompt2: '> '             # PS2
env:                      # variables to set and export
  EDITOR: vim
set: [noclobber]          # options of set -o
shopt: [globstar]         # options of shopt
aliases:
  ll: ls -l
history:
  file: ~/.local/state/hail/history   # HISTFILE
  size: 10000                         # HISTSIZE
  file_size: 20000                    # HISTFILESIZE
  control: [ignoreboth]               # HISTCONTROL
  ignore: [ls, bg]                    # HISTIGNORE
editor:
  vi: false               # edit in vi mode, as set -o vi does
  color: true             # color the line as you type it
  style: onedark          # the style of the colors, by name or path
  styles:                 # the style of a kind of word, over the style
    keyword: 'bold #c678dd'
  bindings:               # key bindings, as lines of an inputrc file
    - '"\C-o": "> output"'
    - 'set completion-ignore-case on'
z: true                   # turn on z, which jumps to a directory that you use often
source:                   # scripts to run, relative to the directory of the file
  - functions.sh
```

Put functions in a bash script, and name the script under `source`.

## The order of the settings

hail applies the settings in this order: `env`, the prompts and the history, `set`, `shopt`, `aliases`, `editor.vi`, `editor.style`, `editor.bindings`, `z`, and then the scripts of `source`. A script can change what the keys set.

hail reads your inputrc file first, and then the lines of `editor.bindings`, as one more inputrc file. So a binding in `config.yaml` replaces a binding of the same keys in your inputrc. Each line is a line that you can give to `bind`. Write each line in single quotes, so that YAML keeps each backslash.

## Jump to a directory with z

`z: true` turns on the builtin `z`, which works as [z.sh](https://github.com/rupa/z) does in bash. `shopt -s hailz` turns it on in a shell, and `shopt -u hailz` turns it off. At each prompt, hail records the working directory in the file `~/.z`. `z foo` then changes to the directory that matches `foo` and that you used most often and most recently:

```bash
z foo        # go to the best directory that matches foo
z -l foo     # list the directories that match foo, with their ranks
z -x         # remove the working directory from ~/.z
```

`z` is off by default. It is written in Go, and hail runs no script for it. `z -l` writes the list to the standard error, as z.sh does. hail and bash with z.sh can share the same `~/.z`.

## The startup files of bash

Under its own name, hail reads no bash startup file: not `~/.bashrc`, `~/.bash_profile`, `~/.bash_login`, `~/.profile` or `~/.bash_logout`. Under the name `bash` or `sh`, it reads the startup files of bash and not `config.yaml`. Read [hail as bash, sh and rbash](/guides/bash-sh-rbash/).
