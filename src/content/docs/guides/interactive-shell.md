---
title: The interactive shell
description: Line editing in emacs or vi mode, history, Tab completion, bash-completion and the keys of bash in hail.
sidebar:
  order: 1
---

On a terminal, hail edits each line with [rline](https://github.com/xo/rline), and reads the key bindings of your inputrc file. It shows `PS1` and `PS2` with the escapes of bash, and runs `PROMPT_COMMAND` and `PS0`.

## History

Up brings back the commands before. Ctrl-R finds a command by a part of it. `history` lists the commands, and `!!` and the other history references expand. The history follows `HISTFILE`, `HISTSIZE`, `HISTCONTROL`, `HISTIGNORE` and `HISTTIMEFORMAT`.

::cast[Up brings back the commands before, Ctrl-R finds a command by a part of it, and history lists the commands.]{name="history"}

## Completion

Tab completes commands, files and variables, and the arguments of a command that `complete` names. So the functions of bash-completion work in hail.

## vi mode

`set -o vi` turns on the keys of vi, and `set -o emacs` turns them off. In `config.yaml`, `editor.vi: true` does the same.

::cast[After set -o vi, Esc and the keys of vi change two words of the line before it runs.]{name="vi"}

## Keys

The keys of bash work, among them:

| Keys | What they do |
| --- | --- |
| Up, Down, Ctrl-R | Go through the history, and search it |
| Tab | Complete the word at the cursor |
| Esc /, Esc !, Esc $, Esc ~, Esc @ | Complete a file, a command, a variable, a user or a host |
| Ctrl-X Ctrl-E | Edit the line in `$VISUAL` or `$EDITOR`, and run it |
| Esc Ctrl-F, Esc Ctrl-B | Move over a shell word, where a quoted string is one word |

`bind` and `set -o vi` change the keys at once. `bind -x` binds a key to a shell command that can read and change `READLINE_LINE`. A few functions of readline are not in hail yet, such as `shell-expand-line` and `magic-space`.

## Colors

hail colors the line as you type it. Read [Styles](/guides/styles/).
