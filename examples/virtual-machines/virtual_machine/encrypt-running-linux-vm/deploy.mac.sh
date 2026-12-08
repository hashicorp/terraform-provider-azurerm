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
  export EXISTING_RESOURCE_GROUP=permanent
  export KEY_VAULT_NAME=permanentkeyvault

  /bin/sh ./deploy.ci.sh

else
  echo "Docker is used to run terraform commands, please install before run:  https://docs.docker.com/docker-for-mac/install/"
fi
