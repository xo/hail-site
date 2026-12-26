#!/usr/bin/env bash
# Writes the sizes and the start times of the page project/comparison. Run it in
# the repository root when recordings/hail-version moves, or when a project of
# src/data/projects.json has a new version:
#
#   bash scripts/measure.sh
#
# It runs on Linux on amd64. It builds the hail of recordings/hail-version four
# times: with every applet, without Perl and Python, without applets, and with
# TinyGo. It builds BusyBox, toybox, brush, turtle and u-root from their source,
# and takes the program of uutils from its release. Each build goes once to
# $XDG_CACHE_HOME/hail-site/measure/, or ~/.cache/hail-site/measure/, in a folder
# for its version. cmd/measure then measures the programs. The first run takes
# many minutes, most of them for TinyGo.
#
# It needs Go, TinyGo, a C compiler, make, Rust and binutils.

set -euo pipefail
cd "$(dirname "$0")/.."
export GOWORK=off CGO_ENABLED=0
root=$PWD

# The versions, which are those of src/data/projects.json, and the SHA-256 of
# each archive.
busybox=1.38.0 busybox_sum=34f9ea6ff8636f2c9241153b9114eefa9e65674a45318ae1ef95bb5f31c53bb2
toybox=0.8.15 toybox_sum=44e2bab43dfe2c171743297631ce558c6d9ed38b87a66fd751cef617574b375e
brush=0.5.0 brush_sum=c55a57d399112d5509b17518e756acb613886702bccfe9243ba2020a664fc066
uutils=0.13.0 uutils_sum=0970b93a3a5ef6a6eba13ab04b4015308bb32da01c7fa2d000f340eed2d7b394
turtle=0.4.0
uroot=0.16.0
hail=$(tr -d '[:space:]' < recordings/hail-version)

for v in "$busybox" "$toybox" "$brush" "$uutils" "$turtle" "$uroot"; do
  if ! grep -q "\"version\": \"[^\"]*$v\"" src/data/projects.json; then
    echo "src/data/projects.json has no project of version $v" >&2
    exit 1
  fi
done

cache=${XDG_CACHE_HOME:-$HOME/.cache}/hail-site/measure
bin=$cache/bin/hail-$hail
work=$cache/work
mkdir -p "$bin" "$work"

# fetch NAME URL SUM: unpacks an archive into $work/NAME, after a check of it.
fetch() {
  rm -rf "${work:?}/$1"
  mkdir -p "$work/$1"
  curl -fsSL -o "$work/$1.archive" "$2"
  echo "$3  $work/$1.archive" | sha256sum --check --quiet
  tar -xf "$work/$1.archive" -C "$work/$1" --strip-components=1
  rm "$work/$1.archive"
}

# module NAME MODULE@VERSION: copies the source of a Go module to $work/NAME.
module() {
  rm -rf "${work:?}/$1"
  cp -r "$(go mod download -json "$2" | sed -n 's/^\t"Dir": "\(.*\)",$/\1/p')" "$work/$1"
  chmod -R u+w "$work/$1"
}

# once NAME VERSION: runs build_NAME, which writes the program to $1, when the
# cache does not hold it. It then links the program into the folder of this run.
once() {
  local out=$cache/$1-$2
  if [ ! -x "$out" ]; then
    echo "building $1 $2"
    "build_${1//-/_}" "$out.new"
    rm -rf "${work:?}/$1"
    mv "$out.new" "$out"
  fi
  ln -sfn "$out" "$bin/$1"
}

build_busybox() {
  fetch busybox "https://busybox.net/downloads/busybox-$busybox.tar.bz2" "$busybox_sum"
  make -C "$work/busybox" defconfig > "$work/busybox.log"
  # The applet tc does not build with the headers of a current Linux.
  sed -i 's/^CONFIG_TC=y$/# CONFIG_TC is not set/' "$work/busybox/.config"
  make -C "$work/busybox" -j4 >> "$work/busybox.log" 2>&1
  cp "$work/busybox/busybox" "$1"
}

build_toybox() {
  fetch toybox "https://landley.net/toybox/downloads/toybox-$toybox.tar.gz" "$toybox_sum"
  make -C "$work/toybox" defconfig > "$work/toybox.log" 2>&1
  make -C "$work/toybox" -j4 >> "$work/toybox.log" 2>&1
  cp "$work/toybox/toybox" "$1"
}

build_brush() {
  fetch brush "https://github.com/reubeno/brush/archive/refs/tags/brush-shell-v$brush.tar.gz" "$brush_sum"
  # Without a name, rustup would fetch the exact Rust that brush pins.
  (cd "$work/brush" && RUSTUP_TOOLCHAIN=${RUSTUP_TOOLCHAIN:-stable} \
    cargo build --quiet --release --locked -j 4 -p brush-shell --features experimental-bundled-coreutils)
  cp "$work/brush/target/release/brush" "$1"
}

build_uutils() {
  fetch uutils "https://github.com/uutils/coreutils/releases/download/$uutils/coreutils-$uutils-x86_64-unknown-linux-gnu.tar.gz" "$uutils_sum"
  cp "$work/uutils/coreutils" "$1"
}

build_turtlebox() {
  GOBIN=$work/turtlebox go install "charm.land/turtle/coreutils/cmd/turtlebox@v$turtle"
  cp "$work/turtlebox/turtlebox" "$1"
}

# makebb of u-root puts the commands into one program. It gets a module of its
# own, because the version of golang.org/x/tools in u-root is too old for Go 1.27.
build_uroot() {
  module uroot "github.com/u-root/u-root@v$uroot"
  rm -rf "$work/makebb"
  mkdir -p "$work/makebb"
  (cd "$work/makebb" && go mod init makebb &&
    go get github.com/u-root/gobusybox/src/cmd/makebb@latest golang.org/x/tools@latest &&
    go build -o makebb github.com/u-root/gobusybox/src/cmd/makebb) > "$work/uroot.log" 2>&1
  (cd "$work/uroot" && ../makebb/makebb -o "$1" ./cmds/core/*) >> "$work/uroot.log" 2>&1
  rm -rf "$work/makebb"
}

# build_go TAGS OUT builds hail with Go.
build_go() {
  GOBIN=$work/hail-go go install -tags "$1" "github.com/xo/hail@$hail"
  mv "$work/hail-go/hail" "$2"
}
build_hail() { build_go "" "$1"; }
build_hail_small() { build_go no_applet_perl,no_applet_python,no_applet_python3 "$1"; }
build_hail_shell() { build_go no_applets "$1"; }
build_hail_tinygo() {
  module hail-tinygo "github.com/xo/hail@$hail"
  (cd "$work/hail-tinygo" && tinygo build -stack-size=8MB -tags noasm -o "$1" .)
}

# TinyGo takes the longest, so it runs beside the other builds.
once hail-tinygo "$hail" &
tinygo=$!
once hail "$hail"
once hail-small "$hail"
once hail-shell "$hail"
once busybox "$busybox"
once toybox "$toybox"
once brush "$brush"
once uutils "$uutils"
once turtlebox "$turtle"
once uroot "$uroot"
wait "$tinygo"

cd "$root"
go build -o "$cache/measure" ./cmd/measure
source=$(go mod download -json "github.com/xo/hail@$hail" | sed -n 's/^\t"Dir": "\(.*\)",$/\1/p')
set -- "$cache/measure" -bin "$bin" -version "$hail" -source "$source"
# The measurement starts copies of hail, so it runs inside the limits of
# systemd-run when it is there, as scripts/record.sh does.
if command -v systemd-run >/dev/null 2>&1 && systemctl --user show-environment >/dev/null 2>&1; then
  set -- systemd-run --user --scope --quiet --collect -p MemoryMax=4G -p TasksMax=512 -- "$@"
fi
exec "$@"
