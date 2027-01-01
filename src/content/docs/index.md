---
title: hail
description: hail is a modern bash shell in pure Go, with syntax highlighting, completion, history and job control, and 356 commands such as sed, awk, Perl, Python, tmux and ssh in one binary.
tableOfContents: false
prev: false
next:
  link: /start/install/
  label: Install hail
hero:
  title: hail
  tagline: A modern bash shell in pure Go, with syntax highlighting, completion, history and job control. One static binary, for Linux, macOS, Windows, FreeBSD, NetBSD, OpenBSD and WebAssembly. Includes coreutils, sed, awk, Perl, Python, tmux, ssh, sshd and other utilities.
  actions:
    - text: Install hail
      link: /start/install/
      variant: secondary
    - text: Try it in your browser
      link: /start/try/
      icon: right-arrow
      variant: primary
    - text: hail on GitHub
      link: https://github.com/xo/hail
      icon: external
      variant: minimal
---

::cast[hail colors a loop and a pipeline as they are typed, runs them, and completes a command, a variable and a file name with Tab.]{name="tour"}

## Features

- **bash 5.3.** hail runs bash scripts with the output, the errors and the exit status of GNU bash 5.3. On 84 of the 86 test files of GNU bash, it gives the answers of bash. Read [Compatibility](/project/compatibility/).
- **A shell for the terminal.** Colors as you type in 168 [styles](/guides/styles/), Tab completion that works with bash-completion, history search, emacs and vi keys, your inputrc, and [job control](/guides/job-control/).
- **One binary.** hail uses no cgo and no C library. It runs natively on [Windows](/guides/windows/), without MSYS or Cygwin.
- **356 commands inside.** A script can use `ls`, `tar`, `curl` or `python3` on a machine that has none of them.
- **Jump to a directory.** [`z foo`](/guides/z/) goes to the directory that matches `foo` and that you use most. It is off by default.
- **One configuration file.** [config.yaml](/guides/configuration/) sets the prompt, aliases, colors and keys of the interactive shell. A script does not read it, so it behaves the same on every machine.

```bash
hail                                  # an interactive shell
hail deploy.sh staging                # run a script
hail -c 'python3 -c "print(6 * 7)"'   # Python, from the same binary
hail --applet=tmux new-session        # tmux, from the same binary
```

## Applets

These are some of the commands inside hail. [All applets](/reference/applets/) has every one, with an example, its flags and how to run it. The [comparison](/project/comparison/) shows them beside BusyBox, toybox, brush, uutils, turtle and u-root.

::applets{names="tmux git python3 perl ssh sshd rsync curl parallel awk sed grep find jq tar zip 7z rar zstd nano less btop top nmap dig mtr"}

## Learn hail

1. [Install hail](/start/install/), or [try it in your browser](/start/try/).
2. Take the [first steps](/start/first-steps/).
3. If you use bash today, read [Coming from bash](/start/coming-from-bash/).
4. Look up an [option](/reference/options/), a [builtin](/reference/builtins/), a [style](/reference/styles/) or an [applet](/reference/applets/).

hail is the hail shell at [github.com/xo/hail](https://github.com/xo/hail). It is not Hail, the Python library for genomics at hail.is.
