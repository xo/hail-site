---
title: Comparison
description: hail beside bash with coreutils, BusyBox, toybox, brush, uutils, turtle and u-root, with a table for each group of commands.
sidebar:
  order: 1
---

Several projects put a shell, or a set of Unix commands, into one program. This page shows what each one has. The versions are those of December 2026.

| Project | Language | License | What it is |
| --- | --- | --- | --- |
| hail | Go | MIT | A bash shell with 284 commands inside |
| [bash](https://www.gnu.org/software/bash/) + [coreutils](https://www.gnu.org/software/coreutils/) | C | GPL-3.0 or later | The shell and the basic commands of most Linux systems, as separate programs |
| [BusyBox](https://busybox.net/) | C | GPL-2.0 | Small versions of many commands, with the shell `ash`, for small systems |
| [toybox](https://landley.net/toybox/) | C | 0BSD | The commands of Android |
| [brush](https://github.com/reubeno/brush) | Rust | MIT | A bash shell, which can hold commands of uutils |
| [uutils](https://github.com/uutils/coreutils) | Rust | MIT | A new version of GNU coreutils, without a shell |
| [turtle](https://github.com/charmbracelet/turtle) | Go | Apache-2.0 | Unix commands as programs and as a Go library, without a shell |
| [u-root](https://github.com/u-root/u-root) | Go | BSD-3-Clause | Commands and boot loaders for the start of a Linux system, with the shell `gosh` |

In each table below, the marks are these:

- ✓ The project has it in a default build.
- ○ The project has it in part, as an experiment, or in a build that you must ask for.
- – The project does not have it.

## Shell features

| | hail | bash + coreutils | BusyBox | toybox | brush | uutils | turtle | u-root |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Runs bash scripts | ✓ | ✓ | ○ | ○ | ✓ | – | – | ○ |
| Line editing with a history | ✓ | ✓ | ✓ | ○ | ✓ | – | – | ✓ |
| Tab completion | ✓ | ✓ | ✓ | – | ✓ | – | – | ✓ |
| Works with the package bash-completion | ✓ | ✓ | – | – | ✓ | – | – | – |
| Job control | ✓ | ✓ | ✓ | – | ✓ | – | – | – |
| Syntax highlighting as you type | ✓ | – | – | – | ○ | – | – | – |
| Suggestions from the history as you type | – | – | – | – | ✓ | – | – | – |

BusyBox `ash` takes some of the syntax of bash, and has no arrays. The shell of toybox is unfinished, and a default build leaves it out. In brush, a setting turns on the syntax highlighting. [Compatibility](/project/compatibility/) has the results of the tests of GNU bash under hail and brush.

## Operating systems

| | hail | bash + coreutils | BusyBox | toybox | brush | uutils | turtle | u-root |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Linux | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| macOS | ✓ | ✓ | ○ | ○ | ✓ | ✓ | ✓ | – |
| Windows, without Cygwin or MSYS | ✓ | – | – | – | ○ | ✓ | ✓ | ○ |
| FreeBSD | ✓ | ✓ | ○ | ○ | ○ | ✓ | ✓ | ○ |
| OpenBSD, NetBSD | ✓ | ✓ | ○ | ○ | ○ | ✓ | ✓ | – |
| WebAssembly | ✓ | – | – | – | ○ | ○ | ○ | – |

The builds of hail for WebAssembly start no process. For brush, Windows is a preview, and the BSD systems only build. BusyBox and toybox aim at Linux, and some of their commands build on other systems.

## Build and use

| | hail | bash + coreutils | BusyBox | toybox | brush | uutils | turtle | u-root |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| One binary holds every command | ✓ | ○ | ✓ | ✓ | ○ | ✓ | ✓ | ✓ |
| Written in a language with memory safety | ✓ | – | – | – | ✓ | ✓ | ✓ | ✓ |
| Takes the options of the GNU commands | ✓ | ✓ | ○ | ○ | ○ | ✓ | ○ | – |
| Packages for use in another program | ○ | – | – | – | ✓ | ○ | ✓ | ○ |

brush holds the commands of uutils only in a build with the feature `experimental-bundled-coreutils`. The packages of hail can change in each release.

## How many commands

::compare{table="count"}

The commands under "Optional" are in the source, and a default build leaves them out. The counts leave out the names of shells, and builtins such as `cd` that only a shell can have. For u-root, the optional commands are those outside its folder `cmds/core`, and most of them are experiments. A Linux system adds more packages to bash and coreutils, such as grep, sed and tar, and this table does not count them.

## Size

A build of hail with its applets gives a shell and the standard commands in one binary. This table compares it with the other ways to get them.

<!-- measure:sizes. Made by scripts/measure.sh. Do not edit. -->

Measured on 2026-12-27 with hail `v0.3.2-0.20261226115855-ca5ceff5eadf`, on Linux on amd64. Sizes are in MB of 10^6 bytes.

| What | Commands | Files | Size | Without symbols |
| --- | ---: | ---: | ---: | ---: |
| bash, the programs of the system that the applets of hail follow, and their shared libraries | 256 | 330 | 111.9 | 111.9 |
| BusyBox | 404 | 1 | 1.1 | 1.1 |
| toybox | 237 | 1 | 0.5 | 0.5 |
| brush with the commands of uutils | 85 | 1 | 17.4 | 17.4 |
| uutils, one program for every command | 107 | 1 | 19.0 | 19.0 |
| turtle, as `turtlebox` | 106 | 1 | 10.2 | 6.7 |
| u-root, the commands of `cmds/core` in one program | 114 | 1 | 16.2 | 16.2 |
| hail, every applet | 283 | 1 | 141.4 | 98.0 |
| hail, without Perl and Python | 280 | 1 | 61.5 | 42.1 |
| hail, no applets, the shell alone | 0 | 1 | 19.0 | 12.8 |
| hail, built with TinyGo | 274 | 1 | 102.2 | 19.7 |

<!-- /measure -->

Every program is built with the default options of its project, and "Without symbols" is its size after `strip`. The first line counts only the commands that the system of the test has. BusyBox is built without `tc`, which does not build on a current Linux. BusyBox, toybox, brush and uutils also need the C library of the system, and only the first line counts it. Neither uutils nor turtle holds a shell.

## Start time

<!-- measure:starts. Made by scripts/measure.sh. Do not edit. -->

The time to run the command `true`, the shortest of 1000 runs, in milliseconds. The processor is Intel(R) Xeon(R) Gold 6248 CPU @ 2.50GHz. Other programs ran on the host at the same time, so the times are longer than on a quiet host.

| What | Time |
| --- | ---: |
| GNU coreutils | 0.7 |
| BusyBox | 1.0 |
| toybox | 1.0 |
| brush with the commands of uutils | 2.5 |
| uutils, one program for every command | 2.7 |
| turtle, as `turtlebox` | 2.9 |
| u-root, the commands of `cmds/core` in one program | 5.2 |
| hail, every applet | 7.4 |
| hail, without Perl and Python | 7.2 |
| hail, built with TinyGo | 2.8 |

<!-- /measure -->

A shell that runs hail does not pay this time, because hail runs most applets in its own process.

## Files and folders

::compare{table="files"}

## Text

::compare{table="text"}

## Compare and patch

::compare{table="compare"}

## Languages and data

::compare{table="languages"}

## Archives and compression

::compare{table="archives"}

## Checksums and encodings

::compare{table="checksums"}

## Network

::compare{table="network"}

## Processes

::compare{table="processes"}

## System

::compare{table="system"}

## Users

::compare{table="users"}

## Terminal

::compare{table="terminal"}

## The shell

::compare{table="shell"}

## Commands that hail does not have

This table has each command that hail lacks and that two or more of the other projects have. Many of them set up a system, such as `mount`, `fdisk` and `init`.

::compare{table="missing"}

A mark says that a project has a command of that name. It does not say that the command has every option.

BusyBox gives smaller programs, with fewer options than those of GNU. hail and uutils follow the GNU commands, so a script that was written for GNU works the same.
