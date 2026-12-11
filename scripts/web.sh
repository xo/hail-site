#!/usr/bin/env bash
# Writes the browser build of hail to public/try/, for the live terminal of
# the site (D14). Run it in the repository root before a build:
#
#   bash scripts/web.sh
#
# It builds the hail of recordings/hail-version with TinyGo for js/wasm,
# with -no-debug and -stack-size=8MB, as the browser build of hail is built,
# and with the build tag of each applet that builds there. It copies the
# wasm_exec.js of that TinyGo, and web/static/worker.js of that hail. The
# build goes to $XDG_CACHE_HOME/hail-site/web/<version>/ once, and then to
# public/try/, which git ignores.
#
# Three applets do not build with TinyGo for js/wasm at the pinned version,
# because they call os.SameFile, which the os package of TinyGo lacks there:
# chroot, cmp and diff. They are left out until hail builds them (W4).

set -euo pipefail
cd "$(dirname "$0")/.."
export GOWORK=off

skip='chroot|cmp|diff'

version=$(tr -d '[:space:]' < recordings/hail-version)
cache=${XDG_CACHE_HOME:-$HOME/.cache}/hail-site/web/$version
out=public/try

if [ ! -f "$cache/main.wasm" ]; then
  src=$(go mod download -json "github.com/xo/hail@$version" | sed -n 's/^\t"Dir": "\(.*\)",$/\1/p')
  tags=$(sed -n 's#^//go:build \(applet_[a-z0-9_]*\).*#\1#p' "$src"/applets/all/*.go \
    | grep -Ev "^applet_($skip)\$" | sort -u | paste -sd, -)
  mkdir -p "$cache"
  echo "building hail $version for the browser in $cache"
  (cd "$src" && tinygo build -no-debug -stack-size=8MB -target wasm -tags "$tags" -o "$cache/main.wasm.new" .)
  mv "$cache/main.wasm.new" "$cache/main.wasm"
  cp "$(tinygo env TINYGOROOT)/targets/wasm_exec.js" "$cache/wasm_exec.js"
  cp "$src/web/static/worker.js" "$cache/worker.js"
  chmod 644 "$cache"/*
fi

mkdir -p "$out"
cp "$cache/main.wasm" "$cache/wasm_exec.js" "$cache/worker.js" "$out/"
echo "wrote $out from hail $version ($(du -h "$out/main.wasm" | cut -f1) of WebAssembly)"
