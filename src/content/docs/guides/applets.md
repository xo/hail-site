---
title: Applets
description: How to run, link, install and choose the 356 commands inside hail, such as ls, ssh, tmux and python3.
sidebar:
  order: 7
---

An applet is a command that is inside the hail binary, such as `ls`, `tar`, `ssh`, `tmux` or `python3`. hail has 356 of them. [All applets](/reference/applets/) has a page for each one, with an example and its flags.

::cast[Links named ls, wc, sort and seq to hail run the applets. hail --applet=wc runs an applet with no link.]{name="applets"}

## Run an applet

In hail, type the name of the applet. hail runs the program on `PATH` when there is one, and the applet when there is none:

```bash
hail -c 'python3 -c "print(6 * 7)"'
```

To run the applet in any case, from any shell, name it on the command line. Every argument after the name goes to the applet:

```bash
hail --applet=wc -l fruits.txt
```

`shopt -u applet_fallback` turns off the applets that have no link. The option is off when hail starts as `bash`, `sh` or `rbash`. `config.yaml` can turn it off under `shopt`.

### Use the applets in place of the programs of the system

`shopt -s hailapplets` turns the order around: hail runs the applet, even when `PATH` has a program of the same name. `shopt -u hailapplets` turns it off, which is the default. `type` shows what runs:

```bash
shopt -s hailapplets
type ls            # ls is an applet of hail
/usr/bin/ls        # a path still runs the program of the system
```

For one script, give the option on the command line. For every interactive shell, put it in `config.yaml`:

```bash
hail -O hailapplets build.sh
```

```yaml
shopt: [hailapplets]
```

Functions and builtins come before both, as in bash. The option counts for the commands of the shell. A program that starts other programs itself, such as `make`, still finds them on `PATH`. In an interactive shell, the same is true of `xargs`, `env` and `find -exec`. To give your applets to those too, link them in a folder, and put it first in `PATH`.

hail v0.3.1 and older versions do not have this option.

## Link the applets

A link to hail with the name of an applet runs the applet, for every program on the system:

```bash
ln -s "$(command -v hail)" ~/bin/jq
```

hail can make a link for each of its applets in a folder that exists, and remove them again. It never replaces a file that is there, and it removes only links to itself:

```bash
mkdir -p ~/hail-applets
hail --install-links="$HOME/hail-applets"
hail --remove-links="$HOME/hail-applets"
```

`hail --list-applets` prints the names of the applets that hail has on your system. For example, `cygpath` is on Windows only.

## Install one applet as a program

Each applet also builds as a program of its own, without the shell:

```bash
go install github.com/xo/hail/cmd/tmux@latest
```

## How an applet behaves

An applet takes the flags of the command that it follows, such as GNU coreutils, and gives its output, its errors and its exit status. The project compares each applet with that command, on test cases and on random runs.

In an interactive shell, each applet runs in a copy of hail by default, so a fault in an applet does not end the shell, and Ctrl-Z stops it as it stops a program. In a script, most applets run in the process of the shell. `shopt applet_process` changes this. Perl, Python and tmux always run in a copy of hail.

## The larger applets

Some applets are large programs, or have a language of their own:

- [`python3`](/reference/applets/python3/) runs CPython 3.14.6, compiled to pure Go, with its standard library. `python` is the same applet.
- [`perl`](/reference/applets/perl/) runs Perl 5.44.0, compiled to pure Go, with its standard library.
- [`tmux`](/reference/applets/tmux/) is a port of tmux to pure Go. Its server is one more copy of hail, and goes on when the shell ends. After an update of hail, `tmux kill-server` ends the old one.
- [`sed`](/reference/applets/sed/) follows GNU sed 4.10. Its engine is a copy of Go.Sed that hail keeps and changes.
- [`awk`](/reference/applets/awk/) runs GoAWK and follows GNU Awk.
- [`jq`](/reference/applets/jq/) runs gojq and follows jq 1.8.
- [`bc`](/reference/applets/bc/) follows GNU bc 1.08.2, and calculates with numbers of any length.
- [`grep`](/reference/applets/grep/) and [`find`](/reference/applets/find/) follow GNU grep 3.12 and GNU findutils 4.11.0.
- [`nano`](/reference/applets/nano/) is a small full-screen editor with the keys of GNU nano.
- [`less`](/reference/applets/less/) follows less 710. It never runs a program and never writes a file.
- [`btop`](/reference/applets/btop/) follows btop 1.4.8, and reads its options and its themes.
- [`ssh`](/reference/applets/ssh/), [`sshd`](/reference/applets/sshd/), [`scp`](/reference/applets/scp/), [`sftp`](/reference/applets/sftp/), [`ssh-agent`](/reference/applets/ssh-agent/) and [`ssh-keygen`](/reference/applets/ssh-keygen/) follow OpenSSH.
- [`rsync`](/reference/applets/rsync/) copies folders between hosts and sends only what changed. It follows rsync 3.5.3, and works with the openrsync of macOS and OpenBSD.
- [`parallel`](/reference/applets/parallel/) runs commands at the same time on this computer, as GNU parallel does.
- [`entr`](/reference/applets/entr/) and [`inotifywait`](/reference/applets/inotifywait/) act when a file changes. They also work on macOS, Windows and the BSD systems.
- [`tput`](/reference/applets/tput/), [`infocmp`](/reference/applets/infocmp/) and [`tic`](/reference/applets/tic/) follow ncurses 6.6. hail holds the entries of 39 common terminals, so they also work on a system without a database of terminals.
- [`curl`](/reference/applets/curl/) and [`wget`](/reference/applets/wget/) send requests over HTTP and HTTPS, with the flags that scripts use most.
- [`tar`](/reference/applets/tar/), [`zip`](/reference/applets/zip/) with [`unzip`](/reference/applets/unzip/), [`7z`](/reference/applets/7z/) and [`rar`](/reference/applets/rar/) make and extract archives that GNU tar, Info-ZIP, 7-Zip and RAR read.
- [`dig`](/reference/applets/dig/), [`drill`](/reference/applets/drill/) and [`nslookup`](/reference/applets/nslookup/) ask DNS servers, and [`mtr`](/reference/applets/mtr/) shows the way to a host.
- [`nmap`](/reference/applets/nmap/) is a port scanner of hail with the option names of Nmap. It is not Nmap.

Some builds leave applets out:

- A build by TinyGo has no Perl, Python, `tmux`, `curl`, `wget`, `dig`, `drill` or `nslookup`.
- The build for a browser has no Perl, Python, `tmux`, `btop`, `dig`, `drill`, `nslookup`, `mtr`, `nmap`, `rsync`, `parallel`, `entr` or `inotifywait`, and none of the applets of SSH.
- A build for a 32-bit processor has no Perl.

## Choose the applets of a build

A build holds every applet. Build tags leave some out:

| Tags | Applets |
| --- | --- |
| None | Every applet |
| `no_applets` | None |
| `no_applets,applet_ls,applet_cp` | `ls` and `cp` only |
| `no_applet_python,no_applet_python3,no_applet_perl` | Every applet but Python and Perl |

```bash
CGO_ENABLED=0 go install -tags no_applets github.com/xo/hail@latest
```

On Linux on amd64, a build without symbols is 111 MB with every applet, 55 MB without Python and Perl, and 13 MB with none. [Comparison](/project/comparison/#size) has the exact sizes, for hail v0.5.0.
