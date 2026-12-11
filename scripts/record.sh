#!/usr/bin/env bash
# Makes the recordings of the site with cmd/record. Run it in the repository
# root, with the names of the scripts of recordings/, or -all:
#
#   bash scripts/record.sh tour
#   bash scripts/record.sh -all
#
# It does three things:
#
# 1. It builds libghostty-vt, the terminal of Ghostty as a library, once.
#    The recorder writes the output of each recording to a terminal of
#    libghostty-vt. The build needs CMake, Zig and a C compiler, and it
#    fetches the source of Ghostty. It goes to
#    $XDG_CACHE_HOME/hail-site/libghostty, or ~/.cache/hail-site/libghostty,
#    in a folder for the version of go.mitchellh.com/libghostty in go.mod.
# 2. It installs the hail of recordings/hail-version, with every applet (the
#    build tag applets), into $XDG_CACHE_HOME/hail-site/hail/<version>/, once,
#    and puts it first on the PATH. So every recording shows that hail, and
#    no other hail of the machine.
# 3. It runs the recorder with the build tag ghostty, inside the limits of
#    systemd-run when it is there, because the recordings start copies of
#    hail.
#
# See docs/RECORDING.md.

set -euo pipefail
cd "$(dirname "$0")/.."
export GOWORK=off

cache_root=${XDG_CACHE_HOME:-$HOME/.cache}/hail-site

module=go.mitchellh.com/libghostty
version=$(go list -m -f '{{.Version}}' "$module")
src=$(go mod download -json "$module@$version" | sed -n 's/^\t"Dir": "\(.*\)",$/\1/p')
cache=$cache_root/libghostty/$version
out=$cache/build/_deps/ghostty-src/zig-out

if [ ! -f "$out/lib/pkgconfig/libghostty-vt.pc" ]; then
  echo "building libghostty-vt $version in $cache"
  rm -rf "$cache"
  mkdir -p "$cache"
  cp -r "$src/." "$cache"
  chmod -R u+w "$cache"
  cmake -S "$cache" -B "$cache/build" -DCMAKE_BUILD_TYPE=Release >/dev/null
  cmake --build "$cache/build" -j "$(nproc 2>/dev/null || echo 4)"
fi

hail_version=$(tr -d '[:space:]' < recordings/hail-version)
bin=$cache_root/hail/$hail_version
if [ ! -x "$bin/hail" ]; then
  echo "installing hail $hail_version in $bin"
  mkdir -p "$bin"
  GOBIN=$bin CGO_ENABLED=0 go install -tags applets "github.com/xo/hail@$hail_version"
fi

export PKG_CONFIG_PATH=$out/lib/pkgconfig${PKG_CONFIG_PATH:+:$PKG_CONFIG_PATH}
export PATH=$bin:$PATH
go build -tags ghostty -o "$cache_root/record" ./cmd/record
if command -v systemd-run >/dev/null 2>&1 && systemctl --user show-environment >/dev/null 2>&1; then
  exec systemd-run --user --scope --quiet --collect -p MemoryMax=4G -p TasksMax=512 \
    -- "$cache_root/record" "$@"
fi
exec "$cache_root/record" "$@"
