#!/bin/bash
# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

set -o errexit -o nounset

if docker -v; then

  # generate a unique string for CI deployment
  KEY=$(env LC_CTYPE=C tr -cd 'a-z' </dev/urandom | head -c 12)
  export KEY
  UPPER=$(env LC_CTYPE=C tr -cd 'A-Z' </dev/urandom | head -c 2)
  DIGITS=$(env LC_CTYPE=C tr -cd '0-9' </dev/urandom | head -c 2)
  PASSWORD=$KEY$UPPER$DIGITS
  export PASSWORD
  export EXISTING_RESOURCE_GROUP=donotdelete
  export EXISTING_WINDOWS_IMAGE_URI=https://tfpermstor.blob.core.windows.net/vhds/osdisk_alBZrO4OlX.vhd
  export EXISTING_STORAGE_ACCOUNT_NAME=donotdeletedisks636
  export CUSTOM_WINDOWS_IMAGE_NAME=WindowsImage
  export WINDOWS_DISK_NAME=osdisk_alBZrO4OlX

  /bin/sh ./deploy.ci.sh

else
  echo "Docker is used to run terraform commands, please install before run:  https://docs.docker.com/docker-for-mac/install/"
fi
