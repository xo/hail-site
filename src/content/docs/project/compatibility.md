---
title: Compatibility
description: How close hail is to GNU bash 5.3 in the test suites, and what hail, a system or a build of hail does not have.
sidebar:
  order: 2
---

hail follows GNU bash 5.3. The project measures this by running test suites under hail and comparing each answer with the answer of bash 5.3 on the same host. The numbers below come from the plan of hail, `docs/PLAN.md`, and change as the work goes on. Each number counts test files or cases, and not a share of every feature of bash.

## The tests of bash and brush

| Suite | hail | brush 0.5.0 |
| --- | --- | --- |
| Test files of GNU bash 5.3 that give the answers of bash | 84 of 86 | 12 of 86 |
| YAML cases of brush that give the answers of bash 5.3 | 3,730 of 3,740 | 2,862 of 3,740 |

bash itself matches its own expected output on 81 of the 86 files on the same host. The count of YAML cases leaves out the 125 cases of features that only brush has.

## The suites of other projects

These suites compare hail with the same bash. A test that passes only when a subshell is a process of its own is skipped, because hail runs a subshell in the same process.

| Suite | Cases that give the answers of bash | Skipped |
| --- | --- | --- |
| Oils spec tests 0.38.0 | 2,727 of 2,735 | 1 |
| yash 2.61, POSIX tests | 7,686 of 9,067 | 1,873 |
| smoosh | 175 of 183 | 3 |
| modernish 0.16.5 | 528 of 528 | 4 |
| bats-core 1.14.0 | 476 of 479 | 1 |
| git 2.56.1 | 33,184 of 33,185 | 8 |
| bash-completion 2.18.0 | 1,652 of 1,745 | 0 |

Most of the cases of yash that differ are signals.

## What bash has and hail does not

- The options `-D` and `--dump-po-strings`. hail ends with status 2 when it gets one of them.
- A few functions of readline, such as `shell-expand-line` and `magic-space`.
- The long texts of `help`. They are under the GPL, so hail has a short text of its own for each builtin.

## What a system does not have

- Windows cannot stop a process, so Ctrl-Z, `fg` and `bg` do not work there. Read [Windows](/guides/windows/).
- Some applets read the kernel or the hardware, and each system gives them something else. An applet that a system cannot support says so.

## What a build does not have

- A build by TinyGo has no Perl, Python or tmux. Outside a browser it has no HTTPS, so it has no `curl` and no `wget`. It also has no `dig`, `drill` or `nslookup`.
- The build for a browser has no Perl, Python or tmux, and leaves out other applets, such as those of SSH. The [applets guide](/guides/applets/#the-larger-applets) names them.
- The builds for WebAssembly start no process. Builtins, functions and applets work there. Read [WebAssembly](/guides/webassembly/).
- A build for a 32-bit processor has no Perl.

## Speed and memory

hail is slower than bash, and it uses more memory. On one host, in the median of 5 runs of a suite of real scripts, a Go build of hail took from 0.16 to 6.8 times the time of bash. The slowest scripts parse or source large files. A subshell is faster than in bash, because it runs on a goroutine.

| Program | `-c 'echo ok'`, median of 21 runs |
| --- | ---: |
| bash | 0.5 ms |
| brush | 1.3 ms |
| hail, Go | 1.7 ms |
| hail, TinyGo | 1.2 ms |

Over the YAML cases that need no terminal, the median peak memory is 3.6 MB for bash, 10.1 MB for a Go build of hail, at most 5.6 MB for a TinyGo build, and 7.2 MB for brush.

## When to use bash and not hail

- You need the speed of bash on a script that parses or sources large files.
- You need a feature that this page lists as missing.
- You need the exact text of `help` from bash. hail gives a short text of its own, unless it is built with the tag `gnubash`.
- You need signed builds. The archives of a release of hail are not signed.

Report a bug or ask for a feature in the [discussions of xo/hail](https://github.com/xo/hail/discussions).
