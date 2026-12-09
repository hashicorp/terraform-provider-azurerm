#!/usr/bin/env bash
# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

# Finds code nothing uses by removing it, then putting generated code back with `make generate`; whatever is still removed is dead.
# Generated resource IDs come back whole, so their unused parts are not reported. Untracked files are not compared, so `git add` new ones first.
# TODO: once make generate no longer creates the resource ID parse and validate files, fold this into golangci-lint as the deadcode linter.

if ! command -v deadcode-golangci >/dev/null; then
    echo "ERROR: deadcode-golangci is not installed. Run 'make tools' to install required tooling."
    exit 1
fi

# the tree as it was before, uncommitted changes included, to compare against at the end
before=$(git stash create)
before=${before:-HEAD}
failed=0

echo "==> Removing code nothing uses with deadcode..."

# acceptance tests are run by name, so nothing in the code calls them
if ! deadcode-golangci -fix -treat-functions-as-used '^TestAcc' -types -empty-files ./...; then
    echo "deadcode failed to run."
    exit 1
fi

# `make generate` would bring back a resource ID nothing uses at all, so look for its deleted parse file first
echo "==> Checking for resource IDs nothing uses..."

for f in $(git diff --name-only --diff-filter=D "$before" -- 'internal/services/*/parse/*.go'); do
    case "$f" in *_test.go) continue ;; esac

    if git show "$before:$f" | grep -q "NOTE: this file is generated via 'go:generate'"; then
        id=$(git show "$before:$f" | sed -n 's/^type \(.*\)Id struct.*/\1/p')
        echo "Nothing uses the resource ID $id ($f): remove its go:generate line, then run 'make generate'."
        failed=1
    fi
done

echo "==> Putting generated code back with make generate..."

if ! make generate; then
    echo "make generate failed."
    exit 1
fi

# removing a function can leave an import unused, which would stop the code building
changed=$(git diff --name-only --diff-filter=M "$before" -- '*.go')

if [ -n "$changed" ]; then
    echo "==> Removing imports left unused..."
    # shellcheck disable=SC2086 # one argument per file
    goimports -w $changed
fi

echo "==> Comparing with the code before..."

if ! git --no-pager diff --exit-code "$before" -- ./; then
    echo "Nothing uses the code removed above. Run 'make deadcode' until it passes to remove it, or mark what should stay with //nolint:deadcode."
    failed=1
fi

exit $failed
