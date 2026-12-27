#!/usr/bin/env bash
# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

# Rewrites the hashes that tool downloads are checked against: .tools/checksums.txt for files from GitHub releases, .tools/checksums-python.txt
# for yamllint and what it needs, and .tools/npm/package-lock.json for markdownlint-cli2 and what it needs. Run it after changing a pinned
# version and commit the result. No tool is downloaded - GitHub, PyPI and npm publish a hash for every file - so it needs gh, curl, python3 and
# npm only.
#
# Usage: ./scripts/tool-checksums.sh <owner/repo> <tag> <pattern matching the files to list> ...
#   e.g. koalaman/shellcheck v0.11.0 'shellcheck-v0.11.0\.(darwin|linux)\.(aarch64|x86_64)\.tar\.xz'
#
# It ends by printing the hashes now on record. ./scripts/tool-checksums.sh show prints them and changes nothing.
set -euo pipefail

sums=.tools/checksums.txt
python=.tools/checksums-python.txt
npm=.tools/npm/package-lock.json

# every release file's hash in full; python and npm packages are summed up, as between them they list a few hundred files
function show {
  echo "==> release files ($sums)"
  cat "$sums"

  echo
  echo "==> python packages ($python)"
  awk '/^[A-Za-z0-9_.-]+==/ { if (name != "") print name ": " count " files, each with a hash"; name = $1; count = 0 } /--hash=sha256:/ { count++ } END { if (name != "") print name ": " count " files, each with a hash" }' "$python"

  echo
  echo "==> npm packages ($npm)"
  python3 -c 'import json, sys; packages = {k: v for k, v in json.load(open(sys.argv[1]))["packages"].items() if "integrity" in v}; top = packages["node_modules/markdownlint-cli2"]; print(top["integrity"] + "  markdownlint-cli2@" + top["version"]); print("and the " + str(len(packages) - 1) + " packages it needs, each with a hash")' "$npm"
}

if [[ "${1:-}" == "show" ]]; then
  show
  exit 0
fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

# release files: the macOS and Linux ones for arm64 and x86_64, keyed by repo and tag so a version bump shows in the diff
while [[ "$#" -gt 0 ]]; do
  repo="$1" tag="$2" pattern="$3"
  shift 3

  gh api "repos/$repo/releases/tags/$tag" --jq '.assets[] | "\(.digest)  \(.name)"' | awk -v key="$repo/$tag/" -v pattern="^${pattern}\$" '$2 ~ pattern { sub(/^sha256:/, "", $1); print $1 "  " key $2 }' >"$tmp/one"

  found=$(awk 'length($1) == 64 { n++ } END { print n + 0 }' "$tmp/one")

  if [[ "$found" -ne 4 ]]; then
    echo "expected a hash for 4 files of $repo $tag matching $pattern, got:" >&2
    cat "$tmp/one" >&2
    exit 1
  fi

  cat "$tmp/one" >>"$tmp/sums"
done

# python packages: every file PyPI has for each pinned version, since which one pip picks depends on the machine
pins=$(grep -oE '^[A-Za-z0-9_.-]+==[^ ]+' "$python")

grep '^#' "$python" >"$tmp/python"
while read -r pin; do
  printf '%s' "$pin" >>"$tmp/python"
  curl -sSfL "https://pypi.org/pypi/${pin%%==*}/${pin##*==}/json" | python3 -c 'import json, sys; print("".join(" \\\n    --hash=sha256:" + h for h in sorted(f["digests"]["sha256"] for f in json.load(sys.stdin)["urls"])))' >>"$tmp/python"
done <<<"$pins"

# npm packages: the lock file lists every package with its hash, and is only rewritten for what package.json changed
npm install --silent --no-audit --no-fund --package-lock-only --ignore-scripts --prefix .tools/npm

mv "$tmp/sums" "$sums"
mv "$tmp/python" "$python"

show
