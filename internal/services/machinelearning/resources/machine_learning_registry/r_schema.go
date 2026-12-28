// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package machine_learning_registry

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name which should be used for this Machine Learning Registry.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringMatch(
				regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9\-_]{2,32}$`),
				"Machine Learning Registry name must be between 3 and 33 characters long. Its first character has to be alphanumeric, and the rest may contain hyphens and underscores. No whitespace is allowed.",
			),
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"location": commonschema.Location(),

		"identity": commonschema.SystemAssignedUserAssignedIdentityRequired(),

		"public_network_access": {
			Description: "The public network access setting for the Machine Learning Registry.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Default:     string(PublicNetworkAccessStateEnabled),
			ValidateFunc: validation.StringInSlice([]string{
				string(PublicNetworkAccessStateEnabled),
				string(PublicNetworkAccessStateDisabled),
			}, false),
		},

		"replication_region": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: replicationRegionSchema(),
			},
		},

		"system_created_storage_account_hierarchical_namespace_enabled": {
			Description: "Whether to enable the hierarchical namespace feature for the system-created Storage Account in the primary region.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
			Default:     false,
		},

		"system_created_storage_account_type": {
			Description: "The Storage Account type for the system-created Storage Account in the primary region.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			ForceNew:    true,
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

		"tags": commonschema.Tags(),
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"discovery_url": {
			Description: "The discovery URL for the Machine Learning Registry.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"intellectual_property_publisher": {
			Description: "The publisher name for the intellectual property associated with the Machine Learning Registry.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"machine_learning_flow_registry_uri": {
			Description: "The ML Flow registry URI for the Machine Learning Registry.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"managed_resource_group_id": {
			Description: "The ID of the managed Resource Group created for the Machine Learning Registry.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"system_created_container_registry_id": {
			Description: "The ID of the system-created container registry in the primary region.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"system_created_container_registry_name": {
			Description: "The name of the system-created container registry in the primary region.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"system_created_storage_account_id": {
			Description: "The ID of the system-created Storage Account in the primary region.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"system_created_storage_account_name": {
			Description: "The name of the system-created Storage Account in the primary region.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}

func (r Resource) CustomizeDiff() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			var model MachineLearningRegistryModel
			if err := metadata.DecodeDiff(&model); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			rawConfig := metadata.ResourceDiff.GetRawConfig().AsValueMap()
			locationKnown := rawConfig["location"].IsWhollyKnown()
			replicationRegionsKnown := rawConfig["replication_region"].IsNull() || rawConfig["replication_region"].IsWhollyKnown()

			if replicationRegionsKnown {
				seenLocations := make(map[string]bool)
				for _, region := range model.ReplicationRegion {
					normalizedLocation := location.Normalize(region.Location)
					if locationKnown && normalizedLocation == location.Normalize(model.Location) {
						return fmt.Errorf("`replication_region` cannot contain the primary `location`: `%s`", model.Location)
					}
					if seenLocations[normalizedLocation] {
						return fmt.Errorf("`replication_region` cannot contain duplicate `location`: `%s`", region.Location)
					}
					seenLocations[normalizedLocation] = true
				}
			}

			if metadata.ResourceDiff.Id() != "" && replicationRegionsKnown {
				oldVal, newVal := metadata.ResourceDiff.GetChange("replication_region")
				oldRegions := oldVal.([]any)
				newRegions := newVal.([]any)

				oldRegionsByLocation := make(map[string]map[string]any)
				for _, r := range oldRegions {
					region := r.(map[string]any)
					oldRegionsByLocation[location.Normalize(region["location"].(string))] = region
				}

				for i, r := range newRegions {
					newRegion := r.(map[string]any)
					oldRegion, exists := oldRegionsByLocation[location.Normalize(newRegion["location"].(string))]
					if !exists {
						continue
					}

					if oldRegion["system_created_storage_account_type"].(string) != newRegion["system_created_storage_account_type"].(string) {
						key := fmt.Sprintf("replication_region.%d.system_created_storage_account_type", i)
						if metadata.ResourceDiff.HasChange(key) {
							if err := metadata.ResourceDiff.ForceNew(key); err != nil {
								return err
							}
						}
					}

					if oldRegion["system_created_storage_account_hierarchical_namespace_enabled"].(bool) != newRegion["system_created_storage_account_hierarchical_namespace_enabled"].(bool) {
						key := fmt.Sprintf("replication_region.%d.system_created_storage_account_hierarchical_namespace_enabled", i)
						if metadata.ResourceDiff.HasChange(key) {
							if err := metadata.ResourceDiff.ForceNew(key); err != nil {
								return err
							}
						}
					}
				}
			}

			return nil
		},
	}
}
