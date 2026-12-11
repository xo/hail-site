---
title: First steps
description: Start hail, run commands, and learn what is the same as bash and what is new.
sidebar:
  order: 3
---

Start hail in your terminal:

```sh
hail
```

The prompt takes the commands of bash. hail colors the line as you type it, and Tab completes commands, variables and files.

::cast[hail colors a loop and a pipeline as they are typed, runs them, and completes a command, a variable and a file name with Tab.]{name="tour"}

## Run a command, a script, or a check

hail takes the command line of bash 5.3:

```sh
hail                         # an interactive shell
hail script.sh arg1 arg2     # run a script
hail -c 'echo "$1"' hail hi  # run a command
hail -n script.sh            # check a script without running it
hail --pretty-print x.sh     # print a script as bash prints it
```

`hail --help` lists the options. The [options reference](/reference/options/) holds the same list.

## Get help

- `help` lists the builtins, and `help NAME` describes one. The [builtins reference](/reference/builtins/) holds the same texts.
- `hail --applet=NAME --help` describes an applet.
- Ask a question in the [discussions of xo/hail](https://github.com/xo/hail/discussions).

## Leave

Type `exit` or press Ctrl-D.

## Next

- [Coming from bash](/start/coming-from-bash/) lists what differs from bash.
- [The interactive shell](/guides/interactive-shell/) shows history, the vi mode and the keys.
- [Configuration](/guides/configuration/) sets the prompt, aliases and the style.
