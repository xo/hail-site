---
title: Applets
description: hail holds 212 applets, such as ls, sort, wc and nano, that run without a program of their own. Build them in, link them, and run them.
sidebar:
  order: 6
---

An applet is a command that hail holds in its own code, such as `ls`, `cp`, `sort` or `wc`. One `hail` binary can then give the standard commands of a system, as BusyBox does in C. A build with the build tag `applets` holds all 212 applets. The [applets reference](/reference/applets/) lists each one, with its `--help`.

::cast[Links named ls, wc, sort and seq to hail run the applets. hail --applet=wc runs an applet with no link.]{name="applets"}

## Build hail with applets

The default build holds no applets. To build every applet in, add the tag `applets`:

```sh
CGO_ENABLED=0 go install -tags applets github.com/xo/hail@latest
```

Each applet also has a tag of its own, such as `applet_ls`, so that a build can hold only the applets that it needs.

## Run an applet

There are three ways to run an applet:

1. Make a link to `hail` with the name of the applet, such as `ls`, in a directory of `PATH`. A program that runs `ls` then starts hail, and hail runs the applet. When hail itself runs `ls` and the search finds a link to hail, it runs the applet without a new program.
2. Run `hail --applet=NAME`, with the arguments of the applet after it.
3. Turn on `shopt -s applet_fallback`. Then an applet runs when the search of `PATH` finds no file of its name. It is off by default.

```sh
ln -s "$(command -v hail)" ~/bin/ls
hail --applet=wc -l notes.txt
shopt -s applet_fallback
```

## How an applet behaves

An applet takes the flags of the GNU command, and gives its output, its errors and its exit status. Its `--help` is short, and is hail's own. The project compares each applet with its reference program, such as GNU coreutils, on test cases and on random runs.

In an interactive shell, each applet runs in a copy of hail by default, so that a fault in an applet does not end the shell. In a script, an applet runs in the process of the shell. `shopt applet_process` changes this.

The applet `awk` runs GoAWK and follows GNU Awk, the applet `sed` follows GNU sed, and the applet `jq` runs gojq and follows jq 1.8. The applet `curl` has the flags of curl that scripts use most, over HTTP and HTTPS. A flag that it does not have ends it with a message that names the flag.

## The full build

The build with the tag `applets` holds no other command that interprets a language, such as `perl` or `python`. The full build of hail adds `python3` and `python`, which run CPython 3.14.6, and `perl`, which runs Perl 5.44.0. These three are guests: programs that the full build holds, and that each run in a copy of hail of their own. The full build is the module `full` of the repository of hail. Build it in a clone of hail, with Go:

```sh
git clone https://github.com/xo/hail.git
cd hail/full
CGO_ENABLED=0 go build -tags applets,guests -o hail .
```

The guests do not build with TinyGo, and they are not in the browser build. `perl` is not in a build for 32 bits. Run a guest from a link with its name, or as `hail --applet=python3`. The file `docs/APPLETS.md` of the repository of hail lists the flags that `python3` and `perl` take.

## nano

The applet `nano` is a small full-screen editor with the keys of GNU nano. Read [hail nano](/guides/nano/).
