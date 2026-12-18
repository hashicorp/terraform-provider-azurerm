#!/usr/bin/env bash
# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

# This script blocks new usages of gradually deprecated patterns in files changed
# relative to origin/main. Each rule here maps to an azproviderlint check that is
# still disabled in .golangci.yml pending cleanup of existing violations — once a
# check is enabled there, remove the matching rule from this script:
#
#   - combined CreateUpdate methods           -> AZR002
#   - d.Get / ResourceData.Get in Delete      -> AZR003
#   - comparing Resource IDs with ==          -> AZR004
#   - os.Getenv("ARM_CLIENT_*") in tests      -> AZT002
#
# If there are valid exceptions to the rules (e.g. using d.Get in delete functions
# for best-effort cleanups), violations can be ignored using a comment directive
# placed on the same line as the violation, or on the line immediately before it:
#
#   // lintignore: gradually-deprecated

# Checks if a given line in a file is ignored using `lintignore: <rule>`
# Arguments:
#   $1: file path
#   $2: line number
#   $3: rule name (e.g. "gradually-deprecated")
#   $4: line content (optional)
function is_ignored {
  local file="$1"
  local line_num="$2"
  local rule="$3"
  local line_content="$4"

  # If line_content is not provided, read it from the file
  if [[ -z "$line_content" ]]; then
    line_content=$(sed -n "${line_num}p" "$file")
  fi

  # Check if the line itself contains lintignore:<rule> (allowing optional spaces)
  if echo "$line_content" | grep -q "lintignore:[[:space:]]*${rule}"; then
    return 0
  fi

  # Check if the preceding line exists and contains lintignore:<rule>
  # shellcheck disable=SC2292 # [ ] refuses a line number that is not a number, where [[ ]] would work it out as arithmetic
  if [ "$line_num" -gt 1 ]; then
    local prev_line_num=$((line_num - 1))
    local prev_line
    prev_line=$(sed -n "${prev_line_num}p" "$file")
    if echo "$prev_line" | grep -q "lintignore:[[:space:]]*${rule}"; then
      return 0
    fi
  fi

  return 1
}

# Filters grep results (in the format file:line:content) and prints only those that are NOT ignored
# Arguments:
#   $1: results string
#   $2: rule name (e.g. "gradually-deprecated")
# Returns 1 if all violations are ignored (i.e. no unignored violations), 0 otherwise.
function filter_violations {
  local results="$1"
  local rule="$2"
  local has_unignored=1

  if [[ -z "$results" ]]; then
    return 1
  fi

  while IFS= read -r line; do
    [[ -z "$line" ]] && continue
    # Extract file, line number, and content
    # Format is file:line:content
    local file
    local line_num
    local content
    file=$(echo "$line" | cut -d: -f1)
    line_num=$(echo "$line" | cut -d: -f2)
    content=$(echo "$line" | cut -d: -f3-)

    # If the line number is not a number, it's not a standard grep -H -n output, skip or treat as unignored
    if ! [[ "$line_num" =~ ^[0-9]+$ ]]; then
      echo "$line"
      has_unignored=0
      continue
    fi

    if ! is_ignored "$file" "$line_num" "$rule" "$content"; then
      echo "$line"
      has_unignored=0
    fi
  done <<<"$results"

  return "$has_unignored"
}

function runGraduallyDeprecatedFunctions {
  echo "==> Checking for use of gradually deprecated functions..."

  changed=$(git diff --diff-filter=AMRC origin/main --name-only --merge-base)
  IFS=$'\n' read -r -d '' -a flist <<<"$changed"

  for f in "${flist[@]}"; do
    # Only check Go files
    if [[ "$f" != *.go ]]; then
      continue
    fi

    # check for new combined CreateUpdate methods
    line=$(grep -H -n "Create:.*CreateUpdate," "$f" -m1)
    if [[ "$line" != "" ]]; then
      unignored=$(filter_violations "$line" "gradually-deprecated")
      if [[ -n "$unignored" ]]; then
        added=$(git diff --diff-filter=AMC origin/main -U0 "$f")
        grep -q "+.*Create:.*CreateUpdate," <<<"$added" && {
          echo "$unignored"
          echo "New Resources should no longer use combined CreateUpdate methods, please"
          echo "split these into two separate Create and Update methods."
          echo ""
          echo "Existing resources can continue to use combined CreateUpdate methods"
          echo "for the moment - but over time these will be split into separate Create and"
          echo "Update methods."
          exit 1
        }
      fi
    fi

    # exceptions to avoid false positives and legacy resources should have their original behaviour preserved
    exceptions=("gradually-deprecated" "/legacy/" "network/ip_group_cidr_resource.go" "network/network_security_group_resource.go" "internal/provider" "vendor/" "internal/acceptance/testing.go" "authorization/client_config_data_source_test.go")
    toSkip=false
    for e in "${exceptions[@]}"; do
      isThisException=$(echo "$f" | grep "$e")
      if [[ "$isThisException" != "" ]]; then
        toSkip=true
      fi
    done
    if [[ "$toSkip" = false ]]; then
      # check for d.Get inside Delete
      deleteFuncName=$(grep -o "Delete: .*," "$f" -m1)
      deleteFuncName=$(grep -o " .*Delete" <<<"$deleteFuncName")
      deleteFuncName=${deleteFuncName// /}
      numbered=$(cat -n "$f")

      if [[ "$deleteFuncName" != "" ]]; then
        deleteMethod=$(sed -n -e "/func $deleteFuncName.*$/,/[[:digit:]]*\treturn nil/{ /func $deleteFuncName$/d; /[[:digit:]]*\treturn nil/d; p; }" <<<"$numbered")
        foundGet=$(echo "$deleteMethod" | grep "d\.Get(.*)" -m1)
        if [[ "$foundGet" != "" ]]; then
          line_num=$(echo "$foundGet" | awk '{print $1}')
          # shellcheck disable=SC2001
          content=$(echo "$foundGet" | sed 's/^[[:space:]]*[0-9]*[[:space:]]*//')
          unignored=$(filter_violations "$f:$line_num:$content" "gradually-deprecated")
          if [[ -n "$unignored" ]]; then
            echo "$f $foundGet"
            echo "Please do not use 'd.Get' within the Delete function as this does not work as expected in Delete"
            exit 1
          fi
        fi
      else
        # check for Get in typed resource
        deleteFuncName=" Delete() sdk.ResourceFunc "
        deleteMethod=$(sed -n -e "/$deleteFuncName.*$/,/[[:digit:]]*\t\t\treturn nil/{ /$deleteFuncName.*$/d; /[[:digit:]]*\t\t\treturn nil/d; p; }" <<<"$numbered")
        foundGet=$(echo "$deleteMethod" | grep "metadata.ResourceData.Get" -m1)
        if [[ "$foundGet" != "" ]]; then
          line_num=$(echo "$foundGet" | awk '{print $1}')
          # shellcheck disable=SC2001
          content=$(echo "$foundGet" | sed 's/^[[:space:]]*[0-9]*[[:space:]]*//')
          unignored=$(filter_violations "$f:$line_num:$content" "gradually-deprecated")
          if [[ -n "$unignored" ]]; then
            echo "$f $foundGet"
            echo "Please do not use 'metadata.ResourceData.Get' within the Delete function as this does not work as expected in Delete"
            exit 1
          fi
        fi
      fi

      # Resource IDs shouldn't be compared by using a.ID() == b.ID() - but instead use the resourceids.Match method
      violations=$(grep -H -n ".ID() ==" "$f")
      if [[ -n "$violations" ]]; then
        unignored=$(filter_violations "$violations" "gradually-deprecated")
        if [[ -n "$unignored" ]]; then
          echo "Resource IDs should not be compared by using a.ID() == b.ID(), but instead use 'resourceids.Match(a, b)"
          echo "which can be found in the Go package 'github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids'."
          echo "These can be found in:"
          echo "$unignored"
          exit 1
        fi
      fi

      ## Test Configurations should NOT use os.GetEnv to load credentials and use these in tests
      ## Instead a User Assigned Identity should be created as a part of the Test Configuration with as
      ## minimal permissions as possible - which can then be cleaned up as a part of the test.

      # Ensure the Test Configuration doesn't use the Client ID
      violations=$(grep -H -n "os.Getenv(\"ARM_CLIENT_ID\")" "$f")
      if [[ -n "$violations" ]]; then
        unignored=$(filter_violations "$violations" "gradually-deprecated")
        if [[ -n "$unignored" ]]; then
          echo "A usage of 'os.Getenv('ARM_CLIENT_ID') has been detected in:"
          echo "$unignored"
          echo ""
          echo "Test Configurations should NOT use 'os.Getenv' to obtain credentials, instead these should"
          echo "create a User Assigned Identity using the 'azurerm_user_assigned_identity' resource, grant"
          echo "it permissions as required - and use that instead of reusing the credentials used for testing purposes."
          exit 1
        fi
      fi

      # Ensure the Test Configuration doesn't use the Client Secret
      violations=$(grep -H -n "os.Getenv(\"ARM_CLIENT_SECRET\")" "$f")
      if [[ -n "$violations" ]]; then
        unignored=$(filter_violations "$violations" "gradually-deprecated")
        if [[ -n "$unignored" ]]; then
          echo "A usage of 'os.Getenv('ARM_CLIENT_SECRET') has been detected in:"
          echo "$unignored"
          echo ""
          echo "Test Configurations should NOT use 'os.Getenv' to obtain credentials, instead these should"
          echo "create a User Assigned Identity using the 'azurerm_user_assigned_identity' resource, grant"
          echo "it permissions as required - and use that instead of reusing the credentials used for testing purposes."
          exit 1
        fi
      fi

      # Ensure the Test Configuration doesn't use the Client Secret
      violations=$(grep -H -n "os.Getenv(\"ARM_CLIENT_SECRET_ALT\")" "$f")
      if [[ -n "$violations" ]]; then
        unignored=$(filter_violations "$violations" "gradually-deprecated")
        if [[ -n "$unignored" ]]; then
          echo "A usage of 'os.Getenv('ARM_CLIENT_SECRET_ALT') has been detected in:"
          echo "$unignored"
          echo ""
          echo "Test Configurations should NOT use 'os.Getenv' to obtain credentials, instead these should"
          echo "create a User Assigned Identity using the 'azurerm_user_assigned_identity' resource, grant"
          echo "it permissions as required - and use that instead of reusing the credentials used for testing purposes."
          exit 1
        fi
      fi
    fi

  done
}

function main {
  if [[ "$GITHUB_ACTIONS_STAGE" == "UNIT_TESTS" ]]; then
    echo "Skipping - the Gradually Deprecated check is separate in Github Actions"
    echo "so this can be skipped as a part of the build process."
    exit 0
  fi

  runGraduallyDeprecatedFunctions
}

main
