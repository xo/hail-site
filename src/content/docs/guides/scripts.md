---
title: Run bash scripts
description: Run a bash script with hail, check it with hail -n, and print it with --pretty-print.
sidebar:
  order: 5
---

hail runs a bash script with the output, the errors and the exit status of bash 5.3. To run a script with hail, put hail in its first line, or run it with `hail script.sh`:

```bash
#!/usr/bin/env hail
```

::cast[hail runs a script with the features of bash 5, gives the same output as bash, and checks a broken script with -n.]{name="scripts"}

## Check a script

`hail -n` reads a script and reports each syntax error without running it. It ends with status 2 when the script has an error.

```sh
hail -n script.sh
```

## Print a script

`hail --pretty-print` prints a script in the layout that bash gives a function:

```sh
hail --pretty-print script.sh
```

## No startup files

hail reads no bashrc for a script, and no `config.yaml`. A script sees only its environment and its arguments. So the same script gives the same result for every user.

## Where hail differs

[Status](/project/status/) lists what hail does not do yet. [Compatibility with bash](/compare/bash/) says how the project measures what hail does.
