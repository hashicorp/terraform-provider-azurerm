// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_blob_inventory_policy

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/storage/2025-08-01/blobinventorypolicies"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func storageBlobInventoryPolicySchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"storage_account_id": commonschema.ResourceIDReferenceRequiredForceNew(&commonids.StorageAccountId{}, "Storage Account"),

		"rules": {
			Type:     pluginsdk.TypeSet,
			Required: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description:  "The name which should be used for this Blob Inventory Policy Rule.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"storage_container_name": {
						Description:  "The Storage Container name to store the blob inventory files for this rule.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validate.StorageContainerName,
					},

					"format": {
						Description:  "The format of the inventory files.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(blobinventorypolicies.PossibleValuesForFormat(), false),
					},

					"schedule": {
						Description:  "The inventory schedule applied by this rule.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(blobinventorypolicies.PossibleValuesForSchedule(), false),
					},

					"scope": {
						Description:  "The scope of the inventory for this rule.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(blobinventorypolicies.PossibleValuesForObjectType(), false),
					},

					"schema_fields": {
						Description: "A list of fields to be included in the inventory. See the [Azure API reference](https://learn.microsoft.com/rest/api/storagerp/blob-inventory-policies/create-or-update#blobinventorypolicydefinition) for all the supported fields.",
						Type:        pluginsdk.TypeList,
						Required:    true,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validation.StringIsNotEmpty,
						},
					},

					"filter": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"blob_types": {
									Description: "A set of blob types. The Storage Account with `is_hns_enabled` is `true` doesn't support `pageBlob`.",
									Type:        pluginsdk.TypeSet,
									Required:    true,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
										ValidateFunc: validation.StringInSlice([]string{
											"blockBlob",
											"appendBlob",
											"pageBlob",
										}, false),
									},
								},

								"created_within_days": {
									Description:  "The number of days in the past to filter blob creation time.",
									Type:         pluginsdk.TypeInt,
									Optional:     true,
									ValidateFunc: validation.IntBetween(1, 36500),
								},

								"include_blob_versions": {
									Description: "Whether to include blob versions in the blob inventory.",
									Type:        pluginsdk.TypeBool,
									Optional:    true,
									Default:     false,
								},

								"include_deleted": {
									Description: "Whether to include deleted blobs in the blob inventory.",
									Type:        pluginsdk.TypeBool,
									Optional:    true,
									Default:     false,
								},

								"include_snapshots": {
									Description: "Whether to include blob snapshots in the blob inventory.",
									Type:        pluginsdk.TypeBool,
									Optional:    true,
									Default:     false,
								},

								"prefix_match": {
									Description: "A set of strings for blob prefixes to be matched.",
									Type:        pluginsdk.TypeSet,
									Optional:    true,
									MaxItems:    10,
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeString,
										ValidateFunc: validation.StringIsNotEmpty,
									},
								},

								"exclude_prefixes": {
									Description: "A set of strings for blob prefixes to be excluded. Maximum of 10 blob prefixes.",
									Type:        pluginsdk.TypeSet,
									Optional:    true,
									MaxItems:    10,
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeString,
										ValidateFunc: validation.StringIsNotEmpty,
									},
								},
							},
						},
					},
				},
			},
		},
	}
}
