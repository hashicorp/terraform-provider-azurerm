#!/usr/bin/env bash
# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

# Runs `terraform validate` on every acceptance test config that `make testcfg` wrote out, against the provider built from this tree,
# so a misspelt property, a missing required one or a bad reference is found without an Azure login.
#
# Usage: testcfg-validate.sh <folder of configs> <terraform to run>
#
# make passes the terraform it downloads at a pinned version, so the result does not depend on the one that is installed.

set -uo pipefail

configs="${1:?usage: testcfg-validate.sh <folder of configs> <terraform to run>}"
TERRAFORM="${2:?usage: testcfg-validate.sh <folder of configs> <terraform to run>}"
export TERRAFORM

cd "$configs" || exit 1
providers="$PWD/.providers"
mkdir -p "$providers/azurerm-alt"

# every config is pointed at the provider built from this tree, never a released one. Some tests sign in a second time under the name
# azurerm-alt, which is the same build
built="$(go env GOPATH)/bin"
ln -sf "$built/terraform-provider-azurerm" "$providers/azurerm-alt/terraform-provider-azurerm-alt"
overrides="    \"hashicorp/azurerm\" = \"$built\""$'\n'"    \"hashicorp/azurerm-alt\" = \"$providers/azurerm-alt\""

# the other providers tests use are fetched once, at the versions the tests pin, and every config is pointed at those copies too
if [[ -f "$providers/providers.tf" ]]; then
  echo "==> Fetching the other providers the tests use..."
  if ! "$TERRAFORM" -chdir="$providers" init -backend=false -input=false >"$providers/init.log" 2>&1; then
    cat "$providers/init.log"
    exit 1
  fi

  while IFS= read -r binary; do
    name="${binary##*/terraform-provider-}"
    overrides+=$'\n'"    \"hashicorp/${name%%_*}\" = \"${binary%/*}\""
  done < <(find -L "$providers/.terraform/providers" -type f -name 'terraform-provider-*')
fi

cat <<RC >"$providers/terraformrc"
provider_installation {
  dev_overrides {
$overrides
  }
  direct {}
}
RC

export TF_CLI_CONFIG_FILE="$providers/terraformrc"
export TF_IN_AUTOMATION=1

# a step marked not-validated is left out: it expects an error, or uses a provider only the test framework has. -query has the query
# file of a query step checked as well
jobs="$(getconf _NPROCESSORS_ONLN)"
echo "==> Validating acceptance test configs, $jobs at a time..."
# shellcheck disable=SC2016 # the $1 and $TERRAFORM are for the inner shell, which gets the file's path as its first argument
find . -name main.tf -print0 | xargs -0 -P "$jobs" -I {} bash -c 'cd "${1%/main.tf}" && [[ ! -e not-validated ]] && "$TERRAFORM" validate -json -no-color -query >validate.json 2>validate.err' _ {}

total="$(find . -name validate.json | wc -l | tr -d ' ')"

unread="$(find . -name validate.json -size 0 | sed 's|^\./||; s|/validate.json$||' | sort)"
errors="$(find . -name validate.json -size +0 -print0 | xargs -0 jq -r '.diagnostics[]? | select(.severity == "error") | "\(input_filename | ltrimstr("./") | rtrimstr("/validate.json"))/\(.range.filename // "main.tf"):\(.range.start.line // 0): \(.summary): \(.detail // "" | gsub("\\s+"; " "))"' | sort)"

if [[ -z "$errors" && -z "$unread" ]]; then
  echo "All $total configs are valid."
  exit 0
fi

echo "------------------------------------------------"
echo ""
echo "Some acceptance test configs are not valid Terraform for this build of the provider. Each line names the"
echo "package (its folder below internal/services), the test and the step the config belongs to, then the line within that step's config:"
echo ""
[[ -n "$errors" ]] && echo "$errors"

if [[ -n "$unread" ]]; then
  echo ""
  echo "Terraform could not check these at all, see validate.err in each folder under $configs:"
  echo "$unread"
fi

echo ""
echo "Fix the config in the test, then run 'make testcfg-validate' to check it. To look at one config, read"
echo "$configs/<package>/<test>/step-<n>/main.tf."
exit 1
