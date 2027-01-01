#!/bin/bash
# The Codemagic fallback must ship the commit the release run is for, even when
# main advances before Codemagic clones it. Runs both real scripts against a
# local git repo; only Codemagic's API (curl), unzip and the macOS build are fakes.
# The cases run side by side, each in its own folder. Give numbers to run only those.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
ROOT=$(mktemp -d)
trap 'rm -rf "$ROOT"' EXIT
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@t

mkdir -p "$ROOT/fake"
cat > "$ROOT/fake/curl" <<'FAKE'
#!/bin/bash
# Codemagic: POST clones main's tip and builds it, GET reports it, -o downloads.
set -euo pipefail
out="" data="" url=""
while [ $# -gt 0 ]; do case "$1" in
  -o) out=$2; shift 2 ;; -d) data=$2; shift 2 ;; -H|-X) shift 2 ;; -*) shift ;; *) url=$1; shift ;;
esac; done
if [ -n "$data" ]; then
  rm -rf "$T/cm"
  git clone -q --depth=1 --branch "$(jq -r .branch <<<"$data")" "file://$T/origin" "$T/cm"
  sha=$(jq -r '.environment.variables.SOURCE_SHA // empty' <<<"$data")
  [[ "$MODE" != ignores-variables* ]] || sha=""
  if (cd "$T/cm" && SOURCE_SHA=$sha bash ops/scripts/codemagic-build.sh) > "$T/cm.log" 2>&1
  then echo finished; else echo failed; fi > "$T/status"
  echo '{"buildId":"b1"}'
elif [ -n "$out" ]; then
  cp "$T"/cm/ops/bin/*.dmg "$out"
else
  name=$(cd "$T/cm/ops/bin" 2>/dev/null && ls -- *.dmg || true)
  [[ "$MODE" != *bundle ]] || name=lokihub_1_artifacts.zip
  jq -n --arg s "$(cat "$T/status")" --arg n "$name" '{build: {status: $s, artefacts: [{name: $n, url: "https://cm/a"}]}}'
fi
FAKE
cat > "$ROOT/fake/unzip" <<'FAKE'
#!/bin/bash
cp "$T"/cm/ops/bin/*.dmg "${@: -1}"
FAKE
chmod +x "$ROOT/fake/curl" "$ROOT/fake/unzip"

commit() { git -C "$T/src" add -A; git -C "$T/src" commit -qm "$1"; git -C "$T/src" push -q origin HEAD:main; }

# run <name> <mode> <what main does meanwhile> <ok|refused>
run() {
  local name=$1 want=$4 got=refused sha
  export MODE=$2 T
  T=$(mktemp -d "$ROOT/case.XXXX")
  git init -q --bare "$T/origin"
  git -C "$T/origin" config uploadpack.allowAnySHA1InWant true   # as on GitHub
  git init -q "$T/src"
  git -C "$T/src" remote add origin "$T/origin"
  mkdir -p "$T/src/ops/scripts" "$T/run"
  cp "$here/codemagic-build.sh" "$T/src/ops/scripts/"
  # shellcheck disable=SC2016
  echo 'mkdir -p ops/bin; cp source.txt "ops/bin/lokihub-desktop-macos-$(cat VERSION).dmg"' > "$T/src/ops/scripts/build-ci-macos.sh"
  echo v9.9.9 > "$T/src/VERSION"; echo steps > "$T/src/codemagic.yaml"; echo released > "$T/src/source.txt"
  commit released
  sha=$(git -C "$T/src" rev-parse HEAD)
  case "$3" in
    advances) echo newer > "$T/src/source.txt"; commit newer ;;
    changes-steps) echo other > "$T/src/codemagic.yaml"; commit steps ;;
  esac
  if (cd "$T/run" && PATH="$ROOT/fake:$PATH" POLL_SECONDS=0 CM_TOKEN=x CM_APP_ID=x CM_WORKFLOW=w \
      REF=main SOURCE_SHA=$sha TAG=v9.9.9 bash "$here/codemagic-dmg.sh") > "$T/log" 2>&1; then got=ok; fi
  if [ "$got" = ok ] && [ "$(cat "$T/run/ops/bin/lokihub-desktop-macos-v9.9.9.dmg")" != released ]; then got="ok, with the wrong commit"; fi
  if [ "$got" = refused ] && [ -e "$T/run/ops/bin" ]; then got="refused, but left a .dmg"; fi
  if [ "$got" != "$want" ]; then
    echo "FAIL $name: wanted $want, got $got"; cat "$T/log" "$T/cm.log"; return 1
  fi
  echo "ok   $name: $got"
}

one() { case "$1" in
  1) run "main stands still"                        normal            stays         ok ;;
  2) run "main advances during the release"         normal            advances      ok ;;
  3) run "main advances, .dmg in a bundle"          bundle            advances      ok ;;
  4) run "main advances, commit not passed on"      ignores-variables advances      refused ;;
  5) run "same, .dmg in a bundle"                   ignores-variables-bundle advances refused ;;
  6) run "main changes codemagic.yaml meanwhile"    normal            changes-steps refused ;;
  *) echo "no case $1"; return 1 ;;
esac; }

[ $# -gt 0 ] || set -- 1 2 3 4 5 6
pids=()
for n in "$@"; do one "$n" & pids+=($!); done
bad=0
for p in "${pids[@]}"; do wait "$p" || bad=1; done
exit "$bad"
