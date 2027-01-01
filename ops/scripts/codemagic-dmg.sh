#!/bin/bash
# Builds the macOS .dmg of commit SOURCE_SHA on Codemagic and downloads it to
# ops/bin/lokihub-desktop-macos-$TAG.dmg. Used by .github/workflows/release.yaml.
# Needs: CM_TOKEN, CM_APP_ID, CM_WORKFLOW, REF (a branch), SOURCE_SHA, TAG.
set -euo pipefail

API=https://api.codemagic.io/builds
if [ -z "${CM_TOKEN:-}" ] || [ -z "${CM_APP_ID:-}" ]; then
  echo "::error::a macOS build was asked for but the CODEMAGIC_API_TOKEN / CODEMAGIC_APP_ID secrets are not set. Connect Codemagic first (see codemagic.yaml)."
  exit 1
fi
[[ "${SOURCE_SHA:-}" =~ ^[0-9a-f]{40}$ ]] || { echo "::error::SOURCE_SHA is not a full commit id"; exit 1; }

echo "Triggering Codemagic build ($CM_WORKFLOW on $REF, at $SOURCE_SHA)..."
# The API takes a branch only; codemagic-build.sh checks SOURCE_SHA out.
payload=$(jq -n --arg app "$CM_APP_ID" --arg wf "$CM_WORKFLOW" --arg ref "$REF" --arg sha "$SOURCE_SHA" \
  '{appId: $app, workflowId: $wf, branch: $ref, environment: {variables: {SOURCE_SHA: $sha}}}')
build_id=$(curl -sS -X POST "$API" \
  -H "x-auth-token: $CM_TOKEN" -H "Content-Type: application/json" -d "$payload" | jq -r '.buildId')
if [ -z "$build_id" ] || [ "$build_id" = "null" ]; then
  echo "::error::Codemagic did not return a buildId"; exit 1
fi

echo "Codemagic buildId=$build_id; polling..."
status=""
for _ in $(seq 1 120); do          # up to ~60 min (30s * 120)
  sleep "${POLL_SECONDS:-30}"
  resp=$(curl -sS "$API/$build_id" -H "x-auth-token: $CM_TOKEN")
  status=$(jq -r '.build.status' <<<"$resp")
  echo "  status=$status"
  case "$status" in
    finished) break ;;
    failed|timeout|canceled|skipped) echo "::error::Codemagic build $status"; exit 1 ;;
  esac
done
[ "$status" = "finished" ] || { echo "::error::Codemagic build did not finish in time (last status: $status)"; exit 1; }

# The .dmg says which commit it was built from. Any other one is refused: it
# would ship under a tag that points at SOURCE_SHA.
want="lokihub-desktop-macos-$TAG-$SOURCE_SHA.dmg"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
url_of() { jq -r --arg suffix "$1" '[.build.artefacts[]? | select(.name | endswith($suffix)) | .url][0] // empty' <<<"$resp"; }

# Codemagic may expose the .dmg directly, or inside its artifacts bundle zip
# (<project>_<n>_artifacts.zip). Handle both.
dmg_url=$(url_of "$want")
bundle_url=$(url_of .zip)
if [ -n "$dmg_url" ]; then
  echo "Downloading $want"
  curl -fsSL -H "x-auth-token: $CM_TOKEN" -o "$tmp/$want" "$dmg_url"
elif [ -n "$bundle_url" ]; then
  echo "Downloading the bundle"
  curl -fsSL -H "x-auth-token: $CM_TOKEN" -o "$tmp/bundle.zip" "$bundle_url"
  unzip -o -j "$tmp/bundle.zip" '*.dmg' -d "$tmp" || true
fi
if [ ! -s "$tmp/$want" ]; then
  echo "::error::Codemagic gave no .dmg built from $SOURCE_SHA"
  jq -r '.build.artefacts[]?.name' <<<"$resp"
  exit 1
fi
mkdir -p ops/bin
mv "$tmp/$want" "ops/bin/lokihub-desktop-macos-$TAG.dmg"
ls -lh ops/bin/*.dmg
