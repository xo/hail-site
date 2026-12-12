---
title: Install hail
description: Download a build of a release of hail, or build hail from source with Go or TinyGo.
sidebar:
  order: 1
---

hail is one program, `hail` (`hail.exe` on Windows). Download a build of a release, or build it from source. To build it, you need [Go](https://go.dev/dl/) 1.27.4 or later, the version that the `go.mod` of hail names.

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

The first release of hail is v0.1.0, and the latest is v0.1.1. The [Releases page](https://github.com/xo/hail/releases) of the repository lists each release with its builds:

- Linux, macOS and Windows on amd64 and arm64.
- FreeBSD and NetBSD on amd64.
- The builds of TinyGo for WASI, `wasip1` and `wasip2`, and for the browser.

Each build is an archive, a `.zip` for Windows and a `.tar.bz2` for the others. It holds the program, `hail`, `hail.exe` or `hail.wasm`, and the file `LICENSE`. The archive for the browser also holds the `wasm_exec.js` of TinyGo. The builds of a release hold no applets. For the applets, build hail with the build tag `applets`. Read [Applets](/guides/applets/).

## The help texts of bash

The texts of `help` in GNU bash are under the GPL, so hail gives a short text of its own for each builtin. The file `CONTRIBUTING.md` of the repository says how to make a build with the texts of bash, with the build tag `gnubash`.
