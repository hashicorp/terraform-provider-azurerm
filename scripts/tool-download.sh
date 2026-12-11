#!/usr/bin/env bash
# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

# Downloads one file from a GitHub release and unpacks one program from it. Stops before unpacking unless the file's hash is the one listed for it
# in .tools/checksums.txt, so a release file that was swapped after the version was pinned fails loudly instead of running.
#
# Usage: ./scripts/tool-download.sh <owner/repo> <tag> <file> <the program's path inside the file> <where to put it>
set -euo pipefail

repo="$1" tag="$2" file="$3" program="$4" out="$5"

sums=.tools/checksums.txt
key="$repo/$tag/$file"

want="$(awk -v key="$key" '$2 == key { print $1 }' "$sums")"
if [[ -z "$want" ]]; then
  echo "$sums has no hash for $key - run 'make tool-checksums' and commit the result" >&2
  exit 1
fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

curl -sSfL -o "$tmp/$file" "https://github.com/$repo/releases/download/$tag/$file"

if command -v sha256sum >/dev/null; then
  got="$(sha256sum "$tmp/$file" | awk '{ print $1 }')"
else
  got="$(shasum -a 256 "$tmp/$file" | awk '{ print $1 }')"
fi

if [[ "$got" != "$want" ]]; then
  echo "wrong hash for $key - $sums has $want but the download is $got, so it was not unpacked" >&2
  exit 1
fi

# unpacked beside the download and moved into place, so a failure never leaves half a program behind
tar -xf "$tmp/$file" -O "$program" >"$tmp/program"
chmod +x "$tmp/program"
mkdir -p "$(dirname "$out")"
mv "$tmp/program" "$out"
