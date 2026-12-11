---
title: Try hail in your browser
description: Run hail and its applets in your browser, in WebAssembly, with nothing to install.
sidebar:
  order: 2
---

This page runs hail in your browser. It is the browser build of hail, made with TinyGo for WebAssembly, with its applets. Press the button to load it. It downloads about 5 MB.

::terminal[Run hail in your browser]

## What runs here

- The shell is the same code as the hail on your computer. Loops, functions, arrays, `[[ ]]`, here-documents and the other features of bash work.
- A browser cannot start a process. So hail runs a command as an applet in its own process, such as `ls`, `cat`, `grep`, `sort`, `wc` and `seq`. A command that is not an applet, such as `git`, does not run.
- The files live in memory, and they end when you leave the page. Nothing goes to a server.
- Three applets, `chroot`, `cmp` and `diff`, are not in this build yet, because they do not build with TinyGo for WebAssembly.
- A full-screen applet, such as `nano`, does not run here yet. It stops with the message that the standard output is not a terminal.

Ctrl-C interrupts the command that runs. When the shell ends, press a key for a new one.

## Try these

```bash
ls -l
cat fruits.txt | sort | uniq -c | sort -rn
for i in $(seq 3); do echo "line $i"; done | rev
declare -A color=([apple]=red [banana]=yellow); echo "${color[banana]}"
help
```
