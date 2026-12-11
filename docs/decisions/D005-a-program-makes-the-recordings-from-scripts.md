# D5. A program makes the recordings from scripts

Status: Proposed. Amended by D8.

Proposed on 2026-12-11, after usql's D5. Each recording is an asciicast v2
file in `public/casts/`, which `cmd/record` writes from a YAML script of the
same name in `recordings/`. The recorder runs hail in a terminal of
libghostty-vt, in a temporary home directory, types each step, and waits for
each output. It also writes the text of the last screen, as a `.txt` file
beside the recording (D13).

## Why

A recording that a program makes from a script can be made again when hail
changes. A person cannot type a long recording twice the same way.

## Costs

The recorder needs libghostty-vt, which is C, and is built once into the
cache by `scripts/record.sh`. The recorder is a tool of the site, and not
part of hail.
