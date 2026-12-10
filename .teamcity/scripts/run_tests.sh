#!/bin/bash

# Runs the acceptance tests for one service.

SERVICE_PATH="%SERVICE_PATH%"
TEST_PREFIX="%TEST_PREFIX%"

# should the filter fail it is treated as finding nothing, and the whole service is tested
mapfile -t TARGET_PKGS < <(go run ./internal/tools/test-pkg-filter -mode=acc -path="$SERVICE_PATH" -run="$TEST_PREFIX" || true)
if [[ "${#TARGET_PKGS[@]}" -eq 0 ]]; then
  TARGET_PKGS=("$SERVICE_PATH/...")
fi

# -count=1 has the tests run every time: the Go cache outlives a build (see go_cache.sh), and without it Go
# answers from the cache rather than run tests which it has already seen pass
#
# the reporter is told when `go test` started so that it can say how long the tests took to compile
# shellcheck disable=SC2312 # the reporter reads what go test prints and fails this step itself when a test or the build fails
go test -v "${TARGET_PKGS[@]}" -ldflags="-s -w" -count=1 -timeout="%TIMEOUT%h" -test.parallel="%PARALLELISM%" -run="$TEST_PREFIX" -json | go run ./internal/tools/teamcity-test-reporter -started-at="$(date +%s)"
