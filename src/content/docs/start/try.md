---
title: Try hail in your browser
description: Run hail and its applets in your browser, in WebAssembly, with nothing to install.
sidebar:
  order: 2
---

This page runs hail in your browser. It is the browser build of hail, made with TinyGo for WebAssembly, with its applets. Press the button to load it. It downloads about 8 MB.

::terminal[Run hail in your browser]

## What runs here

- The shell is the same code as the hail on your computer. Loops, functions, arrays, `[[ ]]`, here-documents and the other features of bash work.
- A browser cannot start a process. So hail runs a command as an applet in its own process, such as `ls`, `cat`, `grep`, `sort`, `wc` and `seq`. A command that is not an applet, such as `git`, does not run.
- The files live in memory, and they end when you leave the page. Nothing goes to a server, unless you run `curl` or `wget`. They use the fetch of the browser, so they reach only a site that allows requests from other pages.
- The shell runs as the user `user`, with the UID 1000, in the home directory `/home/user`. root owns the files of the system.
- `/usr/bin` holds a link to `/usr/bin/hail` for each applet, as on a Linux system, and `/bin` leads to `/usr/bin`. So `command -v ls` prints `/bin/ls`, and `readlink -f /bin/ls` prints `/usr/bin/hail`.
- The page has a terminfo entry for its terminal, so `clear`, `less` and `nano` draw the screen.
- `/dev` holds `null`, `zero`, `full`, `random` and `urandom`, as on Linux.
- The page has no kernel, so it makes up a system. `uname -a` prints `Linux`, the host `hail` and the machine `wasm32`, and `hostname` prints `hail`.
- Perl, Python and tmux are not in this build. [Install hail](/start/install/) to use them.
- A command that needs the processes or the kernel of a real system, such as `ps`, `top`, `free` and `uptime`, is in `/usr/bin` too. It prints that it is not available in this build, and ends with the status 126. Install hail on your computer to run it.
- The page writes `~/.config/hail/config.yaml` with `z: true`, so `z` jumps to a directory that you used before. Type `cd /tmp`, then `cd`, then `z tm`.

Ctrl-C interrupts the command that runs. When the shell ends, press a key for a new one.

## Try these

```bash
ls -l
cat fruits.txt | sort | uniq -c | sort -rn
for i in $(seq 3); do echo "line $i"; done | rev
declare -A color=([apple]=red [banana]=yellow); echo "${color[banana]}"
awk 'length > 5' fruits.txt | sed 's/an/AN/g'
id
uname -a
help
```
