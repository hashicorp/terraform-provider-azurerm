#!/usr/bin/env bash
# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

# Runs `terraform validate` on every acceptance test config that `make testcfg` wrote out, against the provider built from this tree,
# so a misspelt property, a missing required one or a bad reference is found without an Azure login.
#
# Usage: testcfg-validate.sh <folder of configs>

set -uo pipefail

configs="${1:?usage: testcfg-validate.sh <folder of configs>}"
minimum="1.11.0" # the first Terraform that takes write-only properties, which some tests set

version="$(terraform version -json | jq -r '.terraform_version')"
oldest="$(printf '%s\n%s\n' "$minimum" "$version" | sort -V | head -n 1)"
if [[ "$oldest" != "$minimum" ]]; then
  echo "This check needs Terraform $minimum or later, and found $version."
  exit 1
fi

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
  if ! terraform -chdir="$providers" init -backend=false -input=false >"$providers/init.log" 2>&1; then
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

# a step that expects an error is left out, as its config may be invalid on purpose
jobs="$(getconf _NPROCESSORS_ONLN)"
echo "==> Validating acceptance test configs with Terraform $version, $jobs at a time..."
# shellcheck disable=SC2016 # the $1 is for the inner shell, which gets the file's path as its first argument
find . -name main.tf -print0 | xargs -0 -P "$jobs" -I {} bash -c 'cd "${1%/main.tf}" && [[ ! -e expects-error ]] && terraform validate -json -no-color >validate.json 2>validate.err' _ {}

total="$(find . -name validate.json | wc -l | tr -d ' ')"

unread="$(find . -name validate.json -size 0 | sed 's|^\./||; s|/validate.json$||' | sort)"
errors="$(find . -name validate.json -size +0 -print0 | xargs -0 jq -r '.diagnostics[]? | select(.severity == "error") | "\(input_filename | ltrimstr("./") | rtrimstr("/validate.json"))/main.tf:\(.range.start.line // 0): \(.summary): \(.detail // "" | gsub("\\s+"; " "))"' | sort)"

if [[ -z "$errors" && -z "$unread" ]]; then
  echo "All $total configs are valid."
  exit 0
fi

echo "------------------------------------------------"
echo ""
echo "Some acceptance test configs are not valid Terraform for this build of the provider. Each line names the"
echo "package, the test and the step the config belongs to, then the line within that step's config:"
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
