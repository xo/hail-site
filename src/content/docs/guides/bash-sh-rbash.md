---
title: hail as bash, sh and rbash
description: Under the name bash, sh or rbash, hail reads the startup files of bash and acts as that shell.
sidebar:
  order: 8
---

hail reads the name that it starts under. Under its own name, it reads `config.yaml` and no bash startup file. Under the names below, it acts as that shell.

## bash

Started under the name `bash`, hail reads the startup files of bash in place of `config.yaml`:

- A login shell reads `/etc/profile` and the first of `~/.bash_profile`, `~/.bash_login` and `~/.profile`. It runs `~/.bash_logout` when it ends.
- An interactive shell that is not a login shell reads `~/.bashrc`.

The history is in `~/.bash_history`, as in bash. Under its own name, hail keeps the history in its [state directory](/guides/interactive-shell/#history).

hail does not read `/etc/bash.bashrc`, which some systems build into their bash. To try it from bash:

```sh
exec -a bash hail
```

A link named `bash` to hail does the same. Do not put such a link before the real bash in `PATH`. Every script that runs `bash` then runs hail.

## sh

Under the name `sh`, hail turns on POSIX mode. A login shell reads `/etc/profile` and `~/.profile`. An interactive shell reads the file that `$ENV` names.

## rbash

Under the name `rbash`, or with `-r`, hail is a restricted shell, as bash is. It reads what `bash` reads, and uses the same history. A restricted shell is not a sandbox.
