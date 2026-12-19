---
title: Status
description: hail v0.2.0 is the latest release of hail. What works, what does not, and where the plan of hail is.
sidebar:
  order: 1
---

hail v0.1.0 is the first release of hail, and v0.2.0 is the latest. Read [Install hail](/start/install/) to download it or to build it from source. The site shows the hail that the file `recordings/hail-version` of the site names, which is v0.2.0.

## What works

- Scripts, with the output, the errors and the exit status of bash 5.3. Read [Compatibility with bash](/compare/bash/).
- The interactive shell, with line editing, history, completion, colors and job control.
- Builds for Linux, macOS, Windows, FreeBSD and NetBSD with Go, for Linux with TinyGo, and for WASI and the browser.
- 212 applets, and hail nano.
- A full build that adds `python3`, `python` and `perl` as guests. Read [Applets](/guides/applets/#the-full-build).

## What does not work yet

- The options `-D` and `--dump-po-strings`.
- A few functions of readline, such as `shell-expand-line` and `magic-space`.
- Job control on Windows, where a process cannot be stopped.

## Where the plan is

The repository of hail holds the plan in `docs/PLAN.md`, the known work in `docs/BACKLOG.md`, and each decision in `docs/decisions`. Ask a question or report a bug in the [discussions of xo/hail](https://github.com/xo/hail/discussions).
