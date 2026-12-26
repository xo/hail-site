---
title: WebAssembly
description: hail builds for WASI and for the browser, with Go and with TinyGo. Neither build starts a process.
sidebar:
  order: 10
---

hail has two WebAssembly builds. The project builds both with Go and with TinyGo, and tests them on each change.

- The WASI build, for `wasip1` and `wasip2`, runs in a runtime such as wasmtime or wazero. Standard input and output are real there, and a terminal can be.
- The browser build, for `GOOS=js`, runs in a web page, in a Web Worker. The page gives it a terminal, its files and the interrupt.

Neither build can start a process. hail runs builtins, functions and applets there. An external command fails with a clear message. A build that cannot start a process turns on `applet_fallback`, so an applet runs when no file has its name.

## Try it

The page [Try hail in your browser](/start/try/) runs the browser build, made with TinyGo, with the applets, in a terminal of [ghostty-web](https://github.com/coder/ghostty-web).

## Build it

The file `CONTRIBUTING.md` of the repository of hail says how to build and test both builds. To build the WASI build with Go, and run it under [wazero](https://wazero.io), a runtime in pure Go:

```sh
GOOS=wasip1 GOARCH=wasm go build -o hail.wasm .
go install github.com/tetratelabs/wazero/cmd/wazero@v1.12.0
wazero run -mount /:/ -env PWD="$PWD" hail.wasm -c 'echo hi | while read l; do echo "<$l>"; done'
```

The runtime gives hail its files through the directories that it mounts, and its working directory through `$PWD`.

## Put hail on your own page

The folder `web/` of the repository of hail holds a host page and a tool that packs it. The tool builds hail with TinyGo for the browser, and writes the page beside the build:

```sh
go run ./web -o build/web -serve localhost:8099
```

The file `session.json` of the page holds the title, the first lines that the page shows, the style, and the command line, the environment and the files of the shell:

```json
{
  "title": "hail",
  "style": "onedark",
  "banner": "hail, a bash shell in pure Go, running in your browser.\n",
  "options": {
    "args": ["hail"],
    "env": ["HOME=/home/user", "PATH=/bin", "TERM=xterm-256color"],
    "dir": "/home/user",
    "files": {
      "/home/user/welcome.txt": "Welcome to hail.\n"
    }
  }
}
```

The page of hail loads ghostty-web from cdn.jsdelivr.net. This site bundles its own copy of ghostty-web instead.
