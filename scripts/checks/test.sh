#!/usr/bin/env bash
# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0


function runTests {
  echo "==> Running Unit Tests..."
  # shellcheck disable=SC2086
  go test -v $TEST "$TESTARGS" -tags=externalprovider -ldflags="-s -w" -timeout=30s -parallel=20
}

function main {
  runTests
}

main
