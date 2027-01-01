#!/bin/bash
# Starts a Linux package the way a user does, before it is published:
#   start-check.sh <window title> <installed command> <.deb> <.AppImage>
# Each must open its window and draw its page on a virtual screen. The Linux packages
# once shipped without their window code, and nothing but a start shows that.
set -euo pipefail
TITLE=$1 COMMAND=$2 DEB=$3 APPIMAGE=$4

sudo apt-get install -yq xvfb xdotool imagemagick dbus-x11 > /dev/null
sudo apt-get install -yq "$(realpath "$DEB")" > /dev/null
chmod +x "$APPIMAGE"

LEVEL=error
check() { # check <what> <command...>
  WHAT=$1; shift
  HOME=$(mktemp -d); LOG=$HOME/out.log
  export WHAT TITLE HOME LOG LEVEL
  unset XDG_DATA_HOME XDG_CONFIG_HOME XDG_CACHE_HOME
  # No graphics card here: WebKit must draw without one.
  export WEBKIT_DISABLE_DMABUF_RENDERER=1 LIBGL_ALWAYS_SOFTWARE=1
  timeout 180 xvfb-run -a -s '-screen 0 1280x1000x24' dbus-run-session -- bash -c '
    fail() { echo "::$LEVEL title=Start check, $WHAT::$1. Last lines: $(tail -n 8 "$LOG" | cut -c1-250 | tr "\n" "|")"; kill -- -$app 2>/dev/null; exit 1; }
    setsid "$@" > "$LOG" 2>&1 & app=$!
    w= n=0
    for _ in $(seq 60); do
      kill -0 $app 2>/dev/null || fail "it ended by itself"
      w=$(xdotool search --onlyvisible --name "^$TITLE" 2>/dev/null | head -n 1)
      if [ -n "$w" ]; then
        n=$(import -window "$w" png:- 2>/dev/null | identify -format %k - 2>/dev/null)
        [ "${n:-0}" -gt 50 ] && break
      fi
      sleep 1
    done
    [ -n "$w" ] || fail "no window after 60 s"
    [ "${n:-0}" -gt 50 ] || fail "its window stays empty (${n:-0} colours)"
    sleep 5
    kill -0 $app 2>/dev/null || fail "it ended after opening its window"
    echo "::notice title=Start check, $WHAT::opens its window and draws its page"
    kill -- -$app 2>/dev/null; sleep 2; kill -9 -- -$app 2>/dev/null; exit 0
  ' check "$@"
}
check "$(basename "$DEB")" "$COMMAND"
check "$(basename "$APPIMAGE")" "$(realpath "$APPIMAGE")" --appimage-extract-and-run

# The AppImage brings its own WebKit. Does it do without the system's? Only told, for now.
LEVEL=warning
if sudo apt-get purge -yq "libwebkit2gtk-4*" > /dev/null; then
  check "$(basename "$APPIMAGE"), no WebKit installed" "$(realpath "$APPIMAGE")" --appimage-extract-and-run || true
fi
