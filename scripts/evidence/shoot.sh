#!/usr/bin/env bash
# Screenshot an HTML file or a URL to PNG with headless Chrome.
#
#   scripts/evidence/shoot.sh page.html out.png 1100x640
#   scripts/evidence/shoot.sh https://github.com/navirevenge/finance-widget/actions/runs/123 out.png 1280x1400
#
# `evidence report` and `evidence term` print the size to use for their pages.
set -euo pipefail

if [ $# -ne 3 ]; then
  echo "usage: $0 <html-file-or-url> <out.png> <WIDTHxHEIGHT>" >&2
  exit 2
fi
src=$1 out=$2 size=$3
[[ $size =~ ^[0-9]+x[0-9]+$ ]] || { echo "size must look like 1100x640" >&2; exit 2; }

chrome=${CHROME:-"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"}
[ -x "$chrome" ] || { echo "Chrome not found at $chrome (set CHROME=...)" >&2; exit 1; }

case $src in
  http://*|https://*) url=$src ;;
  *) url="file://$(cd "$(dirname "$src")" && pwd)/$(basename "$src")" ;;
esac

"$chrome" --headless=new --disable-gpu --hide-scrollbars --no-first-run \
  --force-device-scale-factor=2 --window-size="${size/x/,}" \
  --virtual-time-budget=15000 --screenshot="$out" "$url" >/dev/null 2>&1
[ -s "$out" ] || { echo "no screenshot written" >&2; exit 1; }
echo "$out"
