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

BusyBox `ash` takes some of the syntax of bash, and has no arrays. The shell of toybox is unfinished, and a default build leaves it out. In brush, a setting turns on the syntax highlighting. [Compatibility with bash](/compare/bash/) has the results of the tests of GNU bash under hail and brush.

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

A mark says that a project has a command of that name. It does not say that the command has every option. [Applets beside coreutils and BusyBox](/compare/applets/) compares the size and the start time.
