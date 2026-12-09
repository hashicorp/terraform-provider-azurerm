// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package acceptance

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/testclient"
)

// ParallelTest is resource.ParallelTest for tests that build their own test case. It runs the test alongside others, or only writes its
// configs out when `make testcfg` has set a folder for them, so call it in place of the test library's.
func ParallelTest(t *testing.T, testCase resource.TestCase) {
	if dir := testclient.WriteConfigsTo(); dir != "" {
		writeStepConfigs(t, dir, testCase)
		return
	}

	resource.ParallelTest(t, testCase)
}

// Test is resource.Test for tests that build their own test case. It runs the test on its own, or only writes its configs out when
// `make testcfg` has set a folder for them, so call it in place of the test library's.
func Test(t *testing.T, testCase resource.TestCase) {
	if dir := testclient.WriteConfigsTo(); dir != "" {
		writeStepConfigs(t, dir, testCase)
		return
	}

	resource.Test(t, testCase)
}

// writeStepConfigs writes each step's Terraform to <dir>/<package>/<test>/step-<n>/main.tf, so a finding's path says which test and step it is in.
// <package> is the test's folder below internal/services, or below internal for a test that is not in a service.
// A query step is written as main.tfquery.hcl beside the config of the step before it, which it reads from. Steps with no Terraform are left
// out, as are steps that run a released provider, which this build's schema cannot judge.
func writeStepConfigs(t *testing.T, dir string, testCase resource.TestCase) {
	packageDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("finding the test's package folder: %+v", err)
	}

	packagePath := filepath.ToSlash(packageDir)
	if i := strings.LastIndex(packagePath, "/internal/"); i >= 0 {
		packagePath = packagePath[i+len("/internal/"):]
	}

	packagePath = strings.TrimPrefix(packagePath, "services/")

	writeOtherProviders(t, dir, testCase)

	config := ""
	for i, step := range testCase.Steps {
		if step.Config == "" {
			continue
		}

		if _, ok := step.ExternalProviders["azurerm"]; ok {
			continue
		}

		stepDir := filepath.Join(dir, filepath.FromSlash(packagePath), t.Name(), fmt.Sprintf("step-%d", i+1))
		if err := os.MkdirAll(stepDir, 0o755); err != nil {
			t.Fatalf("creating %q: %+v", stepDir, err)
		}

		if step.Query {
			if err := os.WriteFile(filepath.Join(stepDir, "main.tfquery.hcl"), []byte(step.Config), 0o644); err != nil {
				t.Fatalf("writing the query for step %d: %+v", i+1, err)
			}
		} else {
			config = step.Config
		}

		if err := os.WriteFile(filepath.Join(stepDir, "main.tf"), []byte(config), 0o644); err != nil {
			t.Fatalf("writing the config for step %d: %+v", i+1, err)
		}

		// a step that expects an error may be invalid on purpose, and a test with its own extra provider uses one only the test framework
		// has, so both are marked for the validate check to leave alone
		if step.ExpectError != nil || len(testCase.ProtoV6ProviderFactories) > 0 {
			if err := os.WriteFile(filepath.Join(stepDir, "not-validated"), nil, 0o644); err != nil {
				t.Fatalf("marking step %d as not to be validated: %+v", i+1, err)
			}
		}

		linkPackageFolders(t, packageDir, stepDir)
	}
}

// writeOtherProviders writes the providers besides azurerm that the test may use, at the versions it pins, to <dir>/.providers/providers.tf.
// Every test writes the same file, and the validate check fetches them from it once.
func writeOtherProviders(t *testing.T, dir string, testCase resource.TestCase) {
	providers := make(map[string]resource.ExternalProvider)
	maps.Copy(providers, testCase.ExternalProviders)
	for _, step := range testCase.Steps {
		maps.Copy(providers, step.ExternalProviders)
	}

	delete(providers, "azurerm")
	if len(providers) == 0 {
		return
	}

	var blocks strings.Builder
	for _, name := range slices.Sorted(maps.Keys(providers)) {
		fmt.Fprintf(&blocks, "    %s = {\n      source  = %q\n      version = %q\n    }\n", name, providers[name].Source, providers[name].VersionConstraint)
	}

	providersDir := filepath.Join(dir, ".providers")
	if err := os.MkdirAll(providersDir, 0o755); err != nil {
		t.Fatalf("creating %q: %+v", providersDir, err)
	}

	if err := os.WriteFile(filepath.Join(providersDir, "providers.tf"), []byte("terraform {\n  required_providers {\n"+blocks.String()+"  }\n}\n"), 0o644); err != nil {
		t.Fatalf("writing the other providers: %+v", err)
	}
}

// linkPackageFolders links the package's folders into the step's folder, as the test framework does, so a config can read `testdata/...`.
func linkPackageFolders(t *testing.T, packageDir string, stepDir string) {
	entries, err := os.ReadDir(packageDir)
	if err != nil {
		t.Fatalf("reading %q: %+v", packageDir, err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		link := filepath.Join(stepDir, entry.Name())
		if _, err := os.Lstat(link); err == nil {
			continue
		}

		if err := os.Symlink(filepath.Join(packageDir, entry.Name()), link); err != nil {
			t.Fatalf("linking %q: %+v", link, err)
		}
	}
}
