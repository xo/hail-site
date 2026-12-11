---
title: Job control
description: Ctrl-Z, jobs, fg, bg, disown, wait and kill with job specs in hail, as in bash.
sidebar:
  order: 4
---

On Unix, hail has job control, as bash has. Ctrl-Z stops the command that runs. `jobs`, `fg`, `bg`, `disown`, `wait` and `kill` take job specs such as `%1` and `%+`. hail reports a job that ended or stopped before the next prompt.

::cast[Ctrl-Z stops less, sleep runs in the background, jobs lists both, fg brings less back, and kill ends sleep.]{name="jobs"}

An applet runs as a job too, so Ctrl-Z, `fg` and `bg` work for an applet as they work for a program.

Windows cannot stop a process, so Ctrl-Z, `fg` and `bg` do not work there.
