#!/bin/bash
# Lets appimage-builder 1.1.0 read two Ubuntu package lists, such as noble and
# noble-updates, where a package has two versions:
#   appimage-builder-versions.sh <folder of the appimagebuilder module>
# It compares them as Python versions and stops at one like "1.21.1ubuntu2". And it
# notes both versions of a package it leaves out as installed, in no fixed order.
# Here dpkg compares them, and only the newest is noted.
set -euo pipefail
apt=$1/modules/deploy/apt

swap() { # swap <file> <old text> <new text>: the old text must be there exactly once
  [ "$(grep -cF -- "$2" "$1")" = 1 ] || { echo "::error::$1 is not the one this patch was written for"; exit 1; }
  OLD=$2 NEW=$3 perl -0pi -e 's/\Q$ENV{OLD}\E/$ENV{NEW}/' "$1"
}
swap "$apt/package.py" \
  'return version.parse(self.version) > version.parse(other.version)' \
  'return subprocess.run(["dpkg", "--compare-versions", self.version, "gt", other.version]).returncode == 0'
swap "$apt/package.py" 'from packaging import version' 'import subprocess'
swap "$apt/deploy.py" \
  'self.apt_venv.set_installed_packages(excluded_packages)' \
  'self.apt_venv.set_installed_packages(self._remove_old_packages(excluded_packages))'
