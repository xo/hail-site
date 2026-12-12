---
title: hail
description: hail is a bash 5.3 shell written in pure Go. It runs bash scripts, it is an interactive shell with colors, completion and job control, and it holds 186 applets.
tableOfContents: false
prev: false
next:
  link: /start/install/
  label: Install hail
hero:
  title: hail
  tagline: A bash shell in pure Go. It runs your bash scripts with the output of bash 5.3, and it is a shell for the terminal, with colors as you type, completion, history and job control. One static binary, for Linux, macOS, Windows, FreeBSD, NetBSD and WebAssembly.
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

hail is the hail shell at [github.com/xo/hail](https://github.com/xo/hail). It is not Hail, the Python library for genomics at hail.is.

## What hail gives you

- The output, the errors and the exit status of GNU bash 5.3. On the tests of GNU bash 5.3, hail gives the answers of bash on 84 of 86 test files. Read [Compatibility with bash](/compare/bash/).
- No cgo and no C library. hail runs natively on Windows, without MSYS or Cygwin, and it builds with TinyGo and for WebAssembly.
- An interactive shell with line editing in emacs or vi mode, your inputrc, history, Tab completion that works with bash-completion, colors as you type in any of 168 styles, and job control.
- Scripts that behave the same on every machine, because hail reads no bashrc. Your settings go in `config.yaml`, which only the interactive shell reads.
- Applets: commands such as `ls`, `sort` and `wc`, and a small editor, `nano`, that run inside the process of hail. Read [Applets](/guides/applets/).

## Learn hail

1. [Install hail](/start/install/), or [try it in your browser](/start/try/).
2. Take the [first steps](/start/first-steps/).
3. If you use bash today, read [Coming from bash](/start/coming-from-bash/).
4. Read a guide, such as [The interactive shell](/guides/interactive-shell/) or [Run bash scripts](/guides/scripts/).
5. Look up an [option](/reference/options/), a [builtin](/reference/builtins/), a [style](/reference/styles/) or an [applet](/reference/applets/).

## Where hail stands

The first release of hail is v0.1.0. Read [Install hail](/start/install/) to download it or to build it, and [Status](/project/status/) for what works and what does not.
