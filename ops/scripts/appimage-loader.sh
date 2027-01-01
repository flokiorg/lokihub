#!/bin/bash
# Puts the program loader (ld-linux) where the programs in an AppImage look for it:
#   appimage-loader.sh <AppDir>
# appimage-builder makes every program look for it under runtime/compat, at the path in
# AppRun.env. It only lands there in Ubuntu 22.04's amd64 packages. On arm64, and on
# Ubuntu 24.04, where /lib is a link to /usr/lib, it stays elsewhere and the AppImage
# ends with "APPRUN_ERROR: No such file or directory".
set -euo pipefail
cd "$1"
loaders=$(sed -n "s/^APPDIR_LIBC_LINKER_PATH=//p" AppRun.env | grep -oE "[^{}', ]+" || true)
[ -n "$loaders" ] || { echo "::error::AppRun.env names no program loader"; exit 1; }
for want in $loaders; do
  if [ -e "runtime/compat/$want" ]; then echo "runtime/compat/$want is there"; continue; fi
  # The loader must be the one of the bundled C library, never this machine's.
  from=$(find . -path ./runtime/default -prune -o -type f -name "$(basename "$want")" -print | head -n 1)
  [ -n "$from" ] || { echo "::error::no $(basename "$want") in the AppImage"; exit 1; }
  mkdir -p "runtime/compat/$(dirname "$want")"
  cp -p "$from" "runtime/compat/$want"
  echo "runtime/compat/$want: copied from $from"
done
