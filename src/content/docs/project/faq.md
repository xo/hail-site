---
title: Questions
description: Short answers about hail, the bash shell in pure Go.
sidebar:
  order: 2
---

## Is hail the same as Hail, the library for genomics?

No. hail is the hail shell at [github.com/xo/hail](https://github.com/xo/hail). Hail at hail.is is a Python library for genomics, and is not related.

## Does hail run my bash scripts?

Yes, in most cases. hail gives the output, the errors and the exit status of bash 5.3. Read [Compatibility with bash](/compare/bash/) for the measures, and [Status](/project/status/) for what is missing.

## Does hail read my ~/.bashrc?

Not under its own name. hail reads `config.yaml` for an interactive shell. Under the name `bash`, it reads the startup files of bash. Read [hail as bash, sh and rbash](/guides/bash-sh-rbash/).

## Why pure Go?

hail links no C library, so one static binary runs on each system, and the same code builds for Windows, TinyGo and WebAssembly.

## Can I use hail as my login shell?

You can, on Unix, with `chsh`. hail v0.1.0 is the first release of hail, so it is safer to start it from your current shell first.

## What is hail built on?

hail started as a port of [brush](https://github.com/reubeno/brush), a bash written in Rust, and follows bash where the two differ. It uses [ox](https://github.com/xo/ox) for the command line, [rline](https://github.com/xo/rline) for line editing, and [transit](https://github.com/xo/transit) for the colors.

## What is the license?

hail is under the MIT license. No file of GNU bash is in its repository.
