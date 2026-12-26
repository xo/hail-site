---
title: Limits
description: What bash has and hail does not, and what each system and build of hail lacks.
sidebar:
  order: 2
---

hail follows GNU bash 5.3. This page lists what it does not have.

## Against bash

- The options `-D` and `--dump-po-strings`. hail ends with status 2 when it gets one of them.
- A few functions of readline, such as `shell-expand-line` and `magic-space`.
- The long texts of `help`. They are under the GPL, so hail has a short text of its own for each builtin.

[Compatibility with bash](/compare/bash/) has the results of the tests of GNU bash.

## By system

- Windows cannot stop a process, so Ctrl-Z, `fg` and `bg` do not work there. Read [Windows](/guides/windows/).
- Some applets read the kernel or the hardware, and each system gives them something else. An applet that a system cannot support says so.

## By build

- A build by TinyGo and the build for a browser have no Perl, no Python and no tmux.
- A build by TinyGo has no HTTPS outside a browser, so it has no `curl` and no `wget`.
- The builds for WebAssembly start no process. Builtins, functions and applets work there. Read [WebAssembly](/guides/webassembly/).

Report a bug or ask for a feature in the [discussions of xo/hail](https://github.com/xo/hail/discussions).
