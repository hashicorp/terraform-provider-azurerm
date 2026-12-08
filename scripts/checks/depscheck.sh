#!/usr/bin/env bash
# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

# Checks the dependencies are in step: go.mod and go.sum are tidy, vendor/ matches them, and the same for the developer tools in .tools.
# Run it with 'make depscheck', from the root of the repo.

set -euo pipefail

echo "==> Checking dependencies.."
./scripts/checks/track2-check.sh

echo "==> Checking source code with go mod tidy..."
go mod tidy

if ! git diff --exit-code -- go.mod go.sum; then
  echo
  echo "Unexpected difference in go.mod/go.sum files. Run 'go mod tidy' command or revert any go.mod/go.sum changes and commit."
  echo "Do not modify files in the vendor/ directory directly."
  exit 1
fi

echo "==> Checking source code with go mod vendor..."
go mod vendor

if ! git diff --compact-summary --exit-code -- vendor; then
  echo
  echo "Unexpected difference in vendor/ directory. Run 'go mod vendor' command or revert any go.mod/go.sum/vendor changes and commit."
  echo "Do not modify files in the vendor/ directory directly."
  exit 1
fi

echo "==> Checking .tools/go.mod with go mod tidy..."
(cd .tools && go mod tidy)

if ! git diff --exit-code -- .tools/go.mod .tools/go.sum; then
  echo
  echo "Unexpected difference in .tools/go.mod/go.sum. Run 'cd .tools && go mod tidy' and commit."
  exit 1
fi

echo "==> Checking .tools/.custom-gcl.yml golangci-lint version matches .tools/go.mod..."
modv=$(cd .tools && go list -m -f '{{.Version}}' github.com/golangci/golangci-lint/v2)
gclv=$(sed -n 's/^version: *//p' .tools/.custom-gcl.yml)

if [ "$modv" != "$gclv" ]; then
  echo
  echo "golangci-lint version mismatch: .tools/go.mod has $modv but .tools/.custom-gcl.yml has $gclv - update .custom-gcl.yml to match."
  exit 1
fi
