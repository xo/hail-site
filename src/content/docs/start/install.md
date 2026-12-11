---
title: Install hail
description: Build hail from source with Go or TinyGo. There is no release yet.
sidebar:
  order: 1
---

hail is one program, `hail` (`hail.exe` on Windows). There is no release yet, so you build it from source. You need [Go](https://go.dev/dl/) 1.27.4 or later, the version that the `go.mod` of hail names.

:::tabs{sync="install"}
::::tab[go install]
Install the shell into `$GOBIN`, which is `~/go/bin` by default:

```sh
CGO_ENABLED=0 go install github.com/xo/hail@latest
```

To include every applet, add the build tag `applets`:

```sh
CGO_ENABLED=0 go install -tags applets github.com/xo/hail@latest
```
::::
::::tab[From a clone]
Clone the repository and build it, with cgo off, so that the binary is static:

```sh
git clone https://github.com/xo/hail.git
cd hail
CGO_ENABLED=0 go build .
```
::::
::::tab[TinyGo (Linux)]
On Linux, you can build hail with [TinyGo](https://tinygo.org). Give TinyGo the flag `-stack-size=8MB`, which hail needs for a deep recursion:

```sh
tinygo build -stack-size=8MB .
```

TinyGo on macOS, Windows, FreeBSD and NetBSD is not supported. Use Go there.
::::
:::

## Make sure that it runs

```sh
hail --version
hail -c 'echo "$BASH_VERSION"'
```

`$BASH_VERSION` reports the release of bash that hail follows. A script that must know that hail runs it tests `$HAIL_VERSION`.

## Releases

Each release will hold builds for Linux, macOS and Windows on amd64 and arm64, for FreeBSD and NetBSD on amd64, and the builds of TinyGo for WASI and for the browser. The [Releases page](https://github.com/xo/hail/releases) of the repository will list them.

## The help texts of bash

The texts of `help` in GNU bash are under the GPL, so hail gives a short text of its own for each builtin. The file `CONTRIBUTING.md` of the repository says how to make a build with the texts of bash, with the build tag `gnubash`.
