// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package testclient

import "os"

// WriteConfigsTo is the folder each test step's Terraform is written to in place of running the test, or empty when tests run as normal.
// It is set by `make testcfg` through ACCTEST_WRITE_CONFIGS_TO, and nothing may reach Azure while it is set.
func WriteConfigsTo() string {
	return os.Getenv("ACCTEST_WRITE_CONFIGS_TO")
}
