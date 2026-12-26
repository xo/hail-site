---
title: The interactive shell
description: Line editing in emacs or vi mode, history, Tab completion, bash-completion and the keys of bash in hail.
sidebar:
  order: 1
---

On a terminal, hail edits each line with [rline](https://github.com/xo/rline), and reads the key bindings of your inputrc file. It shows `PS1` and `PS2` with the escapes of bash, and runs `PROMPT_COMMAND` and `PS0`.

## History

Up brings back the commands before. Ctrl-R finds a command by a part of it. `history` lists the commands, and `!!` and the other history references expand. The history follows `HISTFILE`, `HISTSIZE`, `HISTCONTROL`, `HISTIGNORE` and `HISTTIMEFORMAT`.

hail keeps the history in its state directory: `~/.local/state/hail/history` on Linux and the BSDs, `~/Library/Application Support/hail/history` on macOS, and `%LOCALAPPDATA%\hail\history` on Windows. `XDG_STATE_HOME` moves the directory, and `history.file` in [config.yaml](/guides/configuration/) names another file. hail uses `~/.bash_history` only when it runs [as bash](/guides/bash-sh-rbash/). hail v0.3.1 and older versions always used `~/.bash_history`.

To take the history of bash to hail on Linux, copy it:

```bash
mkdir -p ~/.local/state/hail
cp ~/.bash_history ~/.local/state/hail/history
```

::cast[Up brings back the commands before, Ctrl-R finds a command by a part of it, and history lists the commands.]{name="history"}

`!!` is the command before, `!$` is its last word, and `^old^new` runs the command before with a change. hail prints the line that it expands before it runs it, as bash does.

::cast[!! runs the command before again, !$ takes its last word, and ^old^new changes it.]{name="expansion"}

## Completion

Tab completes commands, files and variables, and the arguments of a command that `complete` names. So the functions of bash-completion work in hail. Source its file, from your `config.yaml` or by hand, and Tab completes the subcommands and the branches of git.

::cast[After hail sources bash-completion, Tab completes git switch and the name of a branch.]{name="completion"}

## Jump to a directory

`z foo` goes to a directory that you used before, from a part of its name. [Jump to a directory with z](/guides/z/) says how to turn it on.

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

Ctrl-X Ctrl-E opens the line in the editor, and runs the line that the editor writes.

::cast[Ctrl-X Ctrl-E opens the line in hail nano, and the shell runs the changed line.]{name="edit-line"}

`bind` and `set -o vi` change the keys at once. `bind -x` binds a key to a shell command that can read and change `READLINE_LINE`.

::cast[bind -x binds Ctrl-T to a command that adds a pipe to tr to the line.]{name="bindx"}

A few functions of readline are not in hail yet, such as `shell-expand-line` and `magic-space`.

## The prompt

hail runs each command of `PROMPT_COMMAND` before it shows `PS1`. `PROMPT_COMMAND` can be a string or an array, as in bash 5.3.

::cast[A second command in PROMPT_COMMAND counts the prompts, and PS1 shows the count.]{name="prompt"}

## Colors

hail colors the line as you type it. Read [Styles](/guides/styles/).
