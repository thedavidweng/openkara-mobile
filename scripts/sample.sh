#!/usr/bin/env bash
# Copies the desktop repository's sample library, whose audio is silent. Never commit it.
set -euo pipefail
cd "$(dirname "$0")/.."
from="${OPENKARA_REPO:-../openkara}/website/preview/sample/library"
if [ ! -d "$from" ]; then
  echo "No sample library in $from. Clone thedavidweng/openkara next to this repository, or set OPENKARA_REPO." >&2
  exit 1
fi
rm -rf sample
mkdir sample
cp -R "$from" sample/library
