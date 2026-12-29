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

# The library is silent, so one song gets four test tones, which tell whether every stem is heard.
if ! command -v ffmpeg >/dev/null || ! command -v ffprobe >/dev/null; then
  echo "Sample library copied. It is silent: install ffmpeg and run this again to hear One Last Kiss."
  exit 0
fi
stems="sample/library/stems/497e71c2f63afd026ce1fb70b4d309471f06bdea1e65bc2be9a898dd0e55ff45"
# Playback ignores stems whose length differs from the song, and reads the format from the content.
# FLAC keeps the exact length, and every ffmpeg can write it.
seconds="$(ffprobe -v error -show_entries format=duration -of csv=p=0 "$stems/drums.ogg")"
tone() {
  ffmpeg -nostdin -v error -y -f lavfi -i "aevalsrc=$2:s=44100:d=$seconds" -ac 2 -f flac "$stems/$1.ogg"
}
tone drums '0.5*sin(2*PI*70*t)*exp(-12*mod(t\,0.5))'
tone bass '0.25*sin(2*PI*110*t)'
tone other '0.12*(sin(2*PI*330*t)+sin(2*PI*415*t))'
tone vocals '0.2*sin(2*PI*(660+8*sin(2*PI*5*t))*t)*gt(mod(t\,4)\,2)'
echo "Sample library copied. One Last Kiss plays test tones: a low beat, a bass note, a chord, and a high note every 4 seconds."
