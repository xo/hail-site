---
title: Applets beside coreutils and BusyBox
description: The size and the start time of hail with its applets, beside bash with GNU coreutils, brush with uutils, and uutils alone.
sidebar:
  order: 2
---

A build of hail with its applets gives a shell and the standard commands in one binary. This page compares it with the other ways to get a shell and its commands. The numbers come from the backlog of hail, item W124, measured on 2026-12-09 on one Linux host on amd64. Sizes are in MB of 10^6 bytes.

## Size

| What | Files | Size | Without symbols |
| --- | ---: | ---: | ---: |
| bash, the 171 reference programs of the applets, and their shared libraries | 200 | 31.33 | 31.33 |
| brush with uutils | 1 | 17.56 | 17.56 |
| uutils, one program for every tool | 1 | 15.01 | 13.77 |
| hail, Go, with applets | 1 | 28.76 | 20.70 |
| hail, TinyGo, with applets | 1 | 51.98 | 10.82 |

hail has more applets since then, and now also Perl, Python and tmux. On 2026-12-26, a build by Go without symbols is 90 MB with every applet, 34 MB without Perl and Python, and 12 MB with no applet.

On 2026-12-09, a TinyGo build of hail with its applets and without symbols was 10.82 MB. Packed with upx, it is 2.45 MB, but it then takes about 110 ms to start.

## Start time

The median of 21 runs, in milliseconds:

| Program | Time |
| --- | ---: |
| `true` of GNU coreutils | 0.3 |
| `true` of uutils, one program for the tool | 0.4 |
| `true` of brush with uutils | 0.8 |
| `true`, a link to hail, TinyGo, applets | 0.5 |
| `true`, a link to hail, Go, applets | 1.3 |

## What differs

- An applet of hail takes the flags of the GNU command, and the project compares its answers with the GNU command. uutils also follows GNU.
- BusyBox gives smaller programs with fewer flags than GNU. hail follows GNU, so a script written on a host with GNU works the same.
- hail and BusyBox both have `awk` and `sed`. The applet `awk` of hail runs GoAWK and follows GNU Awk, and the applet `sed` follows GNU sed.
