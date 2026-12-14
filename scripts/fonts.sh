#!/usr/bin/env bash
# Regenerate the face the profile's figure is lettered in, Red Hat Mono, as the site's
# figures are, from the same pinned upstream file the site's fonts come from
# (mattburton.dev's scripts/fonts.sh): the google/fonts repository at one commit,
# checked against its SHA-256 before use. fonttools runs at a pinned version through
# uv, so the same input gives the same face.
#
# The upstream face is variable; the program that draws the figure reads a static one,
# so the regular weight is cut out of it, and cut down to the characters the site's own
# subsets hold, all that Red Hat Mono has of them. The face is committed: drawing the
# figure never needs this script, uv, or the network.
#
# Usage: make fonts

set -euo pipefail

UPSTREAM_COMMIT=5026800714d07231937d92eb4cceabf06e05d74e
UPSTREAM_URL="https://raw.githubusercontent.com/google/fonts/$UPSTREAM_COMMIT"
FONTTOOLS_VERSION=4.69.1

# upstream path | SHA-256
RHM="ofl/redhatmono/RedHatMono[wght].ttf|253377ac29ccce89cb1b5fb297c69812ffe993b0c436322b3656323ff30fd14f"
RHM_OFL="ofl/redhatmono/OFL.txt|435fbfb7e66988b2a06686a4cb966faec733f35d8fe100a1601573c27f3e0bb8"

cd "$(dirname "$0")/.."
CACHE=build/fonts-upstream
OUT=internal/letters/fonts

command -v uv >/dev/null || { echo "fonts: uv is required: https://docs.astral.sh/uv/" >&2; exit 1; }

sha256() {
  if command -v sha256sum >/dev/null; then sha256sum "$1" | cut -d' ' -f1
  else shasum -a 256 "$1" | cut -d' ' -f1; fi
}

# fetch <path|sha256>: print the path of a verified local copy.
fetch() {
  local path=${1%%|*} want=${1##*|} file
  file="$CACHE/$(echo "$path" | tr '/' '_')"
  if [ ! -f "$file" ] || [ "$(sha256 "$file")" != "$want" ]; then
    mkdir -p "$CACHE"
    curl -sSfL -o "$file.part" "$UPSTREAM_URL/$(echo "$path" | sed 's/\[/%5B/g; s/\]/%5D/g')"
    mv "$file.part" "$file"
  fi
  if [ "$(sha256 "$file")" != "$want" ]; then
    echo "fonts: $path does not match its pinned SHA-256; refusing to use it" >&2
    exit 1
  fi
  echo "$file"
}

mkdir -p "$OUT"
cp "$(fetch "$RHM_OFL")" "$OUT/OFL-RedHatMono.txt"

uv run -q --no-project --with "fonttools==$FONTTOOLS_VERSION" python3 scripts/fonts.py "$OUT" "$(fetch "$RHM")"
