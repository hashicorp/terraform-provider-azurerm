// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package migration

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	"github.com/hashicorp/go-azure-sdk/sdk/environments"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk/sdktest"
)

func TestTableStateV0ToV1(t *testing.T) {
	clouds := []*environments.Environment{
		environments.AzurePublic(),
		environments.AzureChina(),
		environments.AzureUSGovernment(),
	}

	for _, cloud := range clouds {
		t.Logf("[DEBUG] Testing with Cloud %q", cloud.Name)

		input := map[string]any{
			"id":                   "table1",
			"name":                 "table1",
			"storage_account_name": "account1",
		}

		meta := sdktest.ClientProvider{
			Account: &account.ResourceManagerAccount{
				Environment: *cloud,
			},
		}

		suffix, ok := meta.Account.Environment.Storage.DomainSuffix()
		if !ok {
			t.Fatalf("could not determine Storage domain suffix for environment %q", meta.Account.Environment.Name)
		}

		expected := map[string]any{
			"id":                   fmt.Sprintf("https://account1.table.%s/table1", *suffix),
			"name":                 "table1",
			"storage_account_name": "account1",
		}

		actual, err := TableV0ToV1{}.UpgradeFunc()(context.TODO(), input, meta)
		if err != nil {
			t.Fatalf("Expected no error but got: %s", err)
		}

		if !reflect.DeepEqual(expected, actual) {
			t.Fatalf("Expected %+v. Got %+v. But expected them to be the same", expected, actual)
		}

		t.Logf("[DEBUG] Ok!")
	}
}

func TestTableStateV1ToV2(t *testing.T) {
	clouds := []*environments.Environment{
		environments.AzurePublic(),
		environments.AzureChina(),
		environments.AzureUSGovernment(),
	}

	for _, cloud := range clouds {
		t.Logf("[DEBUG] Testing with Cloud %q", cloud.Name)

		meta := sdktest.ClientProvider{
			Account: &account.ResourceManagerAccount{
				Environment: *cloud,
			},
		}
		suffix, ok := meta.Account.Environment.Storage.DomainSuffix()
		if !ok {
			t.Fatalf("could not determine Storage domain suffix for environment %q", meta.Account.Environment.Name)
		}

		input := map[string]any{
			"id":                   fmt.Sprintf("https://account1.table.%s/table1", *suffix),
			"name":                 "table1",
			"storage_account_name": "account1",
		}
		expected := map[string]any{
			"id":                   fmt.Sprintf("https://account1.table.%s/Tables('table1')", *suffix),
			"name":                 "table1",
			"storage_account_name": "account1",
		}

		actual, err := TableV1ToV2{}.UpgradeFunc()(context.TODO(), input, meta)
		if err != nil {
			t.Fatalf("Expected no error but got: %s", err)
		}

		if !reflect.DeepEqual(expected, actual) {
			t.Fatalf("Expected %+v. Got %+v. But expected them to be the same", expected, actual)
		}

		t.Logf("[DEBUG] Ok!")
	}
}
