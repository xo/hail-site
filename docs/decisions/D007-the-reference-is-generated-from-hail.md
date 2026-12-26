# D7. The reference is generated from hail

Status: Proposed.

Proposed on 2026-12-11, after usql's D7. The pages under `reference/` come
from the hail of `recordings/hail-version`. `cmd/gen` installs that hail,
runs it, and writes:

- `reference/options.md`, from `hail --help`
- `reference/builtins.md`, from `compgen -b`, `help -d` and `help NAME`
- `reference/styles.md`, from `hail --list-styles`
- `reference/applets/`, a page for each applet of `applets/manifest.yaml`
  of hail, with its `--help`, and with an example from `cmd/gen/applets.yaml`
  and the output that hail gives for it
- `src/data/applets.json`, the applets by category, for the menu and for the
  directive `::applets`

The generator runs hail with a time limit of 10 seconds, a cap of 1 MB on its
output, and an environment of its own.

## Why

A list copied by hand goes stale the day hail changes. A page made from hail
holds what hail does.

## Costs

The text of `help` is the short text of hail, and not the text of GNU bash,
which is under the GPL.
