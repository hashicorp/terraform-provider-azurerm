#!/bin/bash

# Keeps one copy of each Terraform Core version on the agent, shared by every build, rather than
# downloading it into each build's checkout.
#
# The agent also runs other projects' builds, so what is kept is not trusted: every build checks the kept download against the checksums
# HashiCorp publishes and unpacks a fresh binary from it.

set -e

# parameters are read from the environment rather than pasted in by TeamCity - see scriptVariable() in build_components.kt
TERRAFORM_VERSION="$TERRAFORM_CORE_VERSION"
TERRAFORM_PATH="$TF_ACC_TERRAFORM_PATH"
# versions which no build has used for this many days are deleted
RETENTION_DAYS=14

# the version becomes part of a web address and a path on the agent
if [[ ! "$TERRAFORM_VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$ ]]; then
  echo "\"$TERRAFORM_VERSION\" is not a Terraform Core version."
  exit 1
fi

# https://releases.hashicorp.com/terraform/0.12.28/terraform_0.12.28_linux_amd64.zip
RELEASE_URL="https://releases.hashicorp.com/terraform/$TERRAFORM_VERSION"
ZIP_NAME="terraform_${TERRAFORM_VERSION}_linux_amd64.zip"

VERSION_DIR="$(dirname "$TERRAFORM_PATH")"
CACHE_DIR="$(dirname "$VERSION_DIR")"
ZIP_PATH="$VERSION_DIR/$ZIP_NAME"

mkdir -p "$CACHE_DIR"

# mark this version as in use, then drop the versions nothing has used recently
if [[ -d "$VERSION_DIR" ]]; then
  touch "$VERSION_DIR"
fi
find "$CACHE_DIR" -mindepth 1 -maxdepth 1 -type d -atime +"$RETENTION_DAYS" -exec rm -rf {} +

# downloaded elsewhere and moved into place, so an interrupted build never leaves a partial file behind
DOWNLOAD_DIR="$(mktemp -d "$CACHE_DIR/.download.XXXXXX")"
trap 'rm -rf "$DOWNLOAD_DIR"' EXIT

wget -nv -O"$DOWNLOAD_DIR/SHA256SUMS" "$RELEASE_URL/terraform_${TERRAFORM_VERSION}_SHA256SUMS"
EXPECTED_CHECKSUM="$(awk -v name="$ZIP_NAME" '$2 == name { print $1 }' "$DOWNLOAD_DIR/SHA256SUMS")"

if [[ -z "$EXPECTED_CHECKSUM" ]]; then
  echo "HashiCorp publishes no checksum for $ZIP_NAME."
  exit 1
fi

# sha256sum prints the checksum then the file name, so everything from the first space is cut off when comparing
KEPT_CHECKSUM=""
if [[ -f "$ZIP_PATH" ]]; then
  KEPT_CHECKSUM="$(sha256sum "$ZIP_PATH")"
fi

if [[ "${KEPT_CHECKSUM%% *}" == "$EXPECTED_CHECKSUM" ]]; then
  echo "Terraform Core v$TERRAFORM_VERSION is already on this agent."
else
  wget -nv -O"$DOWNLOAD_DIR/$ZIP_NAME" "$RELEASE_URL/$ZIP_NAME"

  DOWNLOADED_CHECKSUM="$(sha256sum "$DOWNLOAD_DIR/$ZIP_NAME")"
  if [[ "${DOWNLOADED_CHECKSUM%% *}" != "$EXPECTED_CHECKSUM" ]]; then
    echo "The download of $ZIP_NAME does not match the checksum HashiCorp publishes for it."
    exit 1
  fi

  mkdir -p "$VERSION_DIR"
  mv "$DOWNLOAD_DIR/$ZIP_NAME" "$ZIP_PATH"
fi

unzip -q "$ZIP_PATH" terraform -d "$DOWNLOAD_DIR"
mv -f "$DOWNLOAD_DIR/terraform" "$TERRAFORM_PATH"
