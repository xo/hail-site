---
title: Questions
description: Short answers about hail, the bash shell in pure Go.
sidebar:
  order: 3
---

## Is hail the same as Hail, the library for genomics?

No. hail is the hail shell at [github.com/xo/hail](https://github.com/xo/hail). Hail at hail.is is a Python library for genomics, and is not related.

## Does hail run my bash scripts?

Yes. hail gives the output, the errors and the exit status of bash 5.3. [Compatibility with bash](/compare/bash/) has the results of the tests, and [Limits](/project/limits/) lists what is missing.

## Does hail read my ~/.bashrc?

Not under its own name. hail reads `config.yaml` for an interactive shell. Under the name `bash`, it reads the startup files of bash. Read [hail as bash, sh and rbash](/guides/bash-sh-rbash/).

## Why pure Go?

hail links no C library, so one static binary runs on each system, and the same code builds for Windows, TinyGo and WebAssembly.

## Can I use hail as my login shell?

Yes, on Unix. Add the path of hail to `/etc/shells`, and then run `chsh -s` with that path. A login shell under the name `hail` reads `config.yaml` and no startup file of bash. Read [hail as bash, sh and rbash](/guides/bash-sh-rbash/).

## Do I need Python or tmux to use them in hail?

No. They are inside the hail binary, as [applets](/guides/applets/). When a program of the same name is on `PATH`, hail runs that program.

## What is hail built on?

hail started as a port of [brush](https://github.com/reubeno/brush), a bash written in Rust, and follows bash where the two differ. It uses [ox](https://github.com/xo/ox) for the command line, [rline](https://github.com/xo/rline) for line editing, and [transit](https://github.com/xo/transit) for the colors.

## What is the license?

hail is under the MIT license. No file of GNU bash is in its repository. The file `LICENSE` in a release also holds the licenses of the code that hail links.
