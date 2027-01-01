#!/bin/bash
# Runs ON Codemagic (see codemagic.yaml): builds the .dmg of one exact commit.
#
# Codemagic's API starts a build from a branch, never from a commit, and main may
# have moved on since the release run began. So the release passes its commit as
# SOURCE_SHA, this script checks that commit out, and the .dmg's name ends in the
# commit it was built from: codemagic-dmg.sh takes no .dmg without it.
# Without SOURCE_SHA (a build started by hand) it builds what was cloned.
set -euo pipefail

# In a function, so bash has read all of it before the checkout replaces this file.
main() {
  if [ -n "${SOURCE_SHA:-}" ]; then
    [[ "$SOURCE_SHA" =~ ^[0-9a-f]{40}$ ]] || { echo "SOURCE_SHA is not a full commit id: $SOURCE_SHA"; exit 1; }
    git fetch --no-tags --depth=1 origin "$SOURCE_SHA"
    # Codemagic already read its steps and tool versions from the branch's tip.
    git diff --quiet HEAD "$SOURCE_SHA" -- codemagic.yaml || {
      echo "codemagic.yaml changed on the branch since $SOURCE_SHA: this build would mix the two"; exit 1; }
    git checkout --force --detach "$SOURCE_SHA"
  fi
  local sha dmg
  sha=$(git rev-parse HEAD)
  echo "Building $sha"
  rm -f ops/bin/*.dmg
  bash ops/scripts/build-ci-macos.sh
  for dmg in ops/bin/*.dmg; do
    mv "$dmg" "${dmg%.dmg}-$sha.dmg"
  done
  exit 0
}
main
