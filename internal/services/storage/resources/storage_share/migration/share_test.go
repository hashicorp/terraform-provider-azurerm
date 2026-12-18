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
	storageclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/client"
)

func TestShareV0ToV1(t *testing.T) {
	input := map[string]any{
		"id":                   "share1",
		"name":                 "share1",
		"resource_group_name":  "group1",
		"storage_account_name": "account1",
		"quota":                5120,
	}

	expected := map[string]any{
		"id":                   "share1/group1/account1",
		"name":                 "share1",
		"resource_group_name":  "group1",
		"storage_account_name": "account1",
		"quota":                5120,
	}

	actual, err := ShareV0ToV1{}.UpgradeFunc()(context.TODO(), input, sdktest.ClientProvider{})
	if err != nil {
		t.Fatalf("Expected no error but got: %s", err)
	}

	if !reflect.DeepEqual(expected, actual) {
		t.Fatalf("Expected %+v. Got %+v. But expected them to be the same", expected, actual)
	}

	t.Logf("[DEBUG] Ok!")
}

func TestShareV1ToV2(t *testing.T) {
	clouds := []*environments.Environment{
		environments.AzureChina(),
		environments.AzurePublic(),
		environments.AzureUSGovernment(),
	}

	for _, cloud := range clouds {
		t.Logf("[DEBUG] Testing with Cloud %q", cloud.Name)

		input := map[string]any{
			"id":                   "share1/group1/account1",
			"name":                 "share1",
			"resource_group_name":  "group1",
			"storage_account_name": "account1",
			"quota":                5120,
		}

		storageSuffix, ok := cloud.Storage.DomainSuffix()
		if !ok {
			t.Fatalf("determining domain suffix for storage in environment: %s", cloud.Name)
		}

		meta := storageMeta{
			ClientProvider: sdktest.ClientProvider{
				Account: &account.ResourceManagerAccount{
					Environment: *cloud,
				},
			},
			storage: &storageclient.Client{
				StorageDomainSuffix: *storageSuffix,
			},
		}

		expected := map[string]any{
			"id":                   fmt.Sprintf("https://account1.file.%s/share1", *storageSuffix),
			"name":                 "share1",
			"resource_group_name":  "group1",
			"storage_account_name": "account1",
			"quota":                5120,
		}

		actual, err := ShareV1ToV2{}.UpgradeFunc()(context.TODO(), input, meta)
		if err != nil {
			t.Fatalf("Expected no error but got: %s", err)
		}

		if !reflect.DeepEqual(expected, actual) {
			t.Fatalf("Expected %+v. Got %+v. But expected them to be the same", expected, actual)
		}

		t.Logf("[DEBUG] Ok!")
	}
}

// storageMeta is what these tests hand to a migration: the shared stand-in, plus the storage client the migration asks for.
type storageMeta struct {
	sdktest.ClientProvider

	storage *storageclient.Client
}

func (m storageMeta) StorageClient() *storageclient.Client {
	return m.storage
}
