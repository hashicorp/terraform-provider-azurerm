// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package machine_learning_registry

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/machinelearningservices/2025-06-01/registrymanagement"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	machinelearningclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/machinelearning/client"
)

func (r Resource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 60 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := machinelearningclient.From(metadata.Client).RegistryManagement

			var model MachineLearningRegistryModel
			id, err := registrymanagement.ParseRegistryID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			if err := metadata.Decode(&model); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			existing, err := client.RegistriesGet(ctx, *id)
			if err != nil {
				return fmt.Errorf("retrieving %s: %+v", *id, err)
			}

			if existing.Model == nil {
				return fmt.Errorf("retrieving %s: `model` was nil", *id)
			}

			var removedRegions []registrymanagement.RegistryRegionArmDetails
			hasAddedRegions := false

			if metadata.ResourceData.HasChange("replication_region") {
				oldVal, newVal := metadata.ResourceData.GetChange("replication_region")
				oldRegions := oldVal.([]any)
				newRegions := newVal.([]any)

				newLocations := make(map[string]bool)
				for _, r := range newRegions {
					region := r.(map[string]any)
					newLocations[location.Normalize(region["location"].(string))] = true
				}

				keptCount := 0
				for _, r := range oldRegions {
					region := r.(map[string]any)
					loc := region["location"].(string)
					if newLocations[location.Normalize(loc)] {
						keptCount++
						continue
					}

					removedRegions = append(removedRegions, expandRegistryRegionDetail(ReplicationRegion{
						Location:                        loc,
						SystemCreatedStorageAccountType: region["system_created_storage_account_type"].(string),
						HierarchicalNamespaceEnabled:    region["system_created_storage_account_hierarchical_namespace_enabled"].(bool),
					}))
				}

				hasAddedRegions = len(newRegions) > keptCount
			}

			if len(removedRegions) > 0 {
				removeParam := *existing.Model
				removeParam.Properties.RegionDetails = pointer.To(removedRegions)
				if err := client.RegistriesRemoveRegionsThenPoll(ctx, *id, removeParam); err != nil {
					return fmt.Errorf("removing replication regions from %s: %+v", *id, err)
				}

				existing, err = client.RegistriesGet(ctx, *id)
				if err != nil {
					return fmt.Errorf("retrieving %s: %+v", *id, err)
				}
				if existing.Model == nil {
					return fmt.Errorf("retrieving %s: `model` was nil", *id)
				}
			}

			param := *existing.Model

			if metadata.ResourceData.HasChange("tags") {
				param.Tags = pointer.To(model.Tags)
			}

			if metadata.ResourceData.HasChange("identity") {
				expandedIdentity, err := identity.ExpandLegacySystemAndUserAssignedMapFromModel(model.Identity)
				if err != nil {
					return fmt.Errorf("expanding `identity`: %+v", err)
				}

				param.Identity = expandedIdentity
			}

			if metadata.ResourceData.HasChange("public_network_access") {
				param.Properties.PublicNetworkAccess = pointer.To(model.PublicNetworkAccess)
			}

			if hasAddedRegions {
				param.Properties.RegionDetails = pointer.To(expandRegistryRegions(model))
			}

			if err := client.RegistriesCreateOrUpdateThenPoll(ctx, *id, param); err != nil {
				return fmt.Errorf("updating %s: %+v", *id, err)
			}

			return nil
		},
	}
}
