// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package machine_learning_registry

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/machinelearningservices/2025-06-01/registrymanagement"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	machinelearningclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/machinelearning/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (r Resource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := machinelearningclient.From(metadata.Client).RegistryManagement

			id, err := registrymanagement.ParseRegistryID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			resp, err := client.RegistriesGet(ctx, *id)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return metadata.MarkAsGone(id)
				}
				return fmt.Errorf("retrieving %s: %+v", *id, err)
			}

			if resp.Model == nil {
				return fmt.Errorf("retrieving %s: `model` was nil", *id)
			}

			return r.flatten(metadata, id, resp.Model)
		},
	}
}

type ReplicationRegion struct {
	Location                           string `tfschema:"location"`
	SystemCreatedStorageAccountType    string `tfschema:"system_created_storage_account_type"`
	HierarchicalNamespaceEnabled       bool   `tfschema:"system_created_storage_account_hierarchical_namespace_enabled"`
	SystemCreatedStorageAccountId      string `tfschema:"system_created_storage_account_id"`
	SystemCreatedStorageAccountName    string `tfschema:"system_created_storage_account_name"`
	SystemCreatedAcrId                 string `tfschema:"system_created_container_registry_id"`
	SystemCreatedContainerRegistryName string `tfschema:"system_created_container_registry_name"`
}

func replicationRegionSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"location": commonschema.LocationWithoutForceNew(),

		"system_created_storage_account_hierarchical_namespace_enabled": {
			Description: "Whether to enable the hierarchical namespace feature for the system-created Storage Account in this region.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"system_created_storage_account_type": {
			Description: "The Storage Account type for the system-created Storage Account in this region.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Default:     systemCreatedStorageAccountTypeDefault,
			ValidateFunc: validation.StringInSlice([]string{
				"Standard_LRS",
				"Standard_GRS",
				"Standard_RAGRS",
				"Standard_ZRS",
				"Standard_GZRS",
				"Standard_RAGZRS",
				"Premium_LRS",
				"Premium_ZRS",
			}, false),
		},

		"system_created_container_registry_id": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"system_created_container_registry_name": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"system_created_storage_account_id": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"system_created_storage_account_name": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},
	}
}

type PublicNetworkAccessState string

const (
	PublicNetworkAccessStateEnabled  PublicNetworkAccessState = "Enabled"
	PublicNetworkAccessStateDisabled PublicNetworkAccessState = "Disabled"
)

const systemCreatedStorageAccountTypeDefault = "Standard_LRS"
