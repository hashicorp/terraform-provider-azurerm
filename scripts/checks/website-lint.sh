#!/usr/bin/env bash
# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

# Checks the website docs: every page has the right file extension, no Microsoft link names a language, and each page has the sections the
# registry expects. Run it with 'make website-lint', from the root of the repo, which also builds the tfproviderdocs it uses.

set -euo pipefail

echo "==> Checking documentation for .html.markdown extension present"
if ! find website/docs -type f -not -name "*.html.markdown" -print -exec false {} +; then
  echo "ERROR: file extension should be .html.markdown"
  echo "All documentation files must use the .html.markdown extension."
  exit 1
fi

echo "==> Checking for locale-specific Microsoft Learn links..."
if grep -rnE '(learn|docs)\.microsoft\.com/[a-z]{2}-[a-z]{2}/' website/; then
  echo
  echo "Remove the locale segment (e.g. /en-us/) from Microsoft Learn links so readers are served their own language."
  exit 1
fi

echo "==> Checking documentation for errors..."
if ! tfproviderdocs check -provider-name=azurerm -require-resource-subcategory -allowed-resource-subcategories-file website/allowed-subcategories; then
  echo
  echo "Documentation validation failed. Check that your docs follow the provider documentation format."
  echo "See: contributing/topics/guide-new-resource.md for documentation requirements."
  exit 1
fi
