#!/bin/bash

# Runs the acceptance tests for one service.

SERVICE_PATH="%SERVICE_PATH%"
TEST_PREFIX="%TEST_PREFIX%"

mapfile -t TARGET_PKGS < <(go run ./internal/tools/test-pkg-filter -mode=acc -path="$SERVICE_PATH" -run="$TEST_PREFIX")
if [ "${#TARGET_PKGS[@]}" -eq 0 ]; then
  TARGET_PKGS=("$SERVICE_PATH/...")
fi

# -count=1 has the tests run every time: the Go cache outlives a build (see go_cache.sh), and without it Go
# answers from the cache rather than run tests which it has already seen pass
#
# the reporter is told when `go test` started so that it can say how long the tests took to compile
#
# the externalprovider tag has the tests start the provider as its own program, built once, so that each test is not built with all of it
go test -v "${TARGET_PKGS[@]}" -tags=externalprovider -ldflags="-s -w" -count=1 -timeout="%TIMEOUT%h" -test.parallel="%PARALLELISM%" -run="$TEST_PREFIX" -json | go run ./internal/tools/teamcity-test-reporter -started-at="$(date +%s)"
