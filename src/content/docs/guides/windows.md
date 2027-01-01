---
title: Windows
description: "hail runs natively on Windows, without MSYS or Cygwin. It finds programs by PATHEXT and runs scripts with a #! line."
sidebar:
  order: 9
---

hail runs natively on Windows, without MSYS or Cygwin. Build it with Go, as on any other system. A build of TinyGo for Windows is not supported.

- hail finds a program by the extensions of `PATHEXT`.
- It runs a script with a `#!` line through the program that the line names, as Git for Windows does. So `#!/usr/bin/env python3` runs `python3.exe`.
- It reads scripts with CRLF line ends.
- It shows paths as Git Bash does, as in `/c/Users`.
- `config.yaml` is in `%AppData%\hail`.
- `/dev/tty` is the console, so `ssh` can ask a question there, and `less` and `nano` read their keys from it.
- [`sshd`](/reference/applets/sshd/) serves the user who starts it, from hail v0.5.0 on.

## What differs on Windows

- `<(command)` and `>(command)` give the path of a temporary file, because no program of Windows can open `/dev/fd/N`.
- Windows cannot stop a process, so Ctrl-Z, `fg` and `bg` do not work.
- `sshd` does not check who can change `authorized_keys`. Make sure that no other user can.
- `sem` does not work yet.
