// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package machine_learning_registry

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerregistry/2025-11-01/registries"
	"github.com/hashicorp/go-azure-sdk/resource-manager/machinelearningservices/2025-06-01/registrymanagement"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) flatten(metadata sdk.ResourceMetaData, id *registrymanagement.RegistryId, registry *registrymanagement.RegistryTrackedResource) error {
	identityIds, err := identity.FlattenLegacySystemAndUserAssignedMapToModel(registry.Identity)
	if err != nil {
		return fmt.Errorf("flattening `identity` %s: %+v", *id, err)
	}

	prop := registry.Properties
	model := MachineLearningRegistryModel{
		Name:                           id.RegistryName,
		ResourceGroupName:              id.ResourceGroupName,
		Identity:                       identityIds,
		Location:                       location.Normalize(registry.Location),
		PublicNetworkAccess:            pointer.From(prop.PublicNetworkAccess),
		Tags:                           pointer.From(registry.Tags),
		MachineLearningFlowRegistryUri: pointer.From(prop.MlFlowRegistryUri),
		DiscoveryUrl:                   pointer.From(prop.DiscoveryURL),
		IntellectualPropertyPublisher:  pointer.From(prop.IntellectualPropertyPublisher),
	}

	if prop.ManagedResourceGroup != nil {
		resourceGroupId, err := commonids.ParseResourceGroupID(pointer.From(prop.ManagedResourceGroup.ResourceId))
		if err != nil {
			return err
		}
		model.ManagedResourceGroup = resourceGroupId.ID()
	}

	regions, err := flattenRegistryRegionDetails(prop.RegionDetails)
	if err != nil {
		return fmt.Errorf("flattening `region_details` %s: %+v", *id, err)
	}

	for _, region := range regions {
		if location.Normalize(region.Location) == location.Normalize(registry.Location) {
			model.SystemCreatedStorageAccountType = region.SystemCreatedStorageAccountType
			model.SystemCreatedStorageAccountHierarchicalNamespaceEnabled = region.HierarchicalNamespaceEnabled
			model.SystemCreatedStorageAccountId = region.SystemCreatedStorageAccountId
			model.SystemCreatedStorageAccountName = region.SystemCreatedStorageAccountName
			model.SystemCreatedContainerRegistryId = region.SystemCreatedAcrId
			model.SystemCreatedContainerRegistryName = region.SystemCreatedContainerRegistryName
		} else {
			model.ReplicationRegion = append(model.ReplicationRegion, region)
		}
	}

	if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, id); err != nil {
		return err
	}

	return metadata.Encode(&model)
}

func flattenRegistryRegionDetails(input *[]registrymanagement.RegistryRegionArmDetails) ([]ReplicationRegion, error) {
	result := make([]ReplicationRegion, 0)
	if input == nil || len(*input) == 0 {
		return result, nil
	}

	for _, item := range *input {
		var region ReplicationRegion
		region.Location = location.Normalize(pointer.From(item.Location))

		if sa := pointer.From(item.StorageAccountDetails); len(sa) > 0 {
			if systemAccount := sa[0].SystemCreatedStorageAccount; systemAccount != nil {
				region.SystemCreatedStorageAccountType = pointer.From(systemAccount.StorageAccountType)
				region.HierarchicalNamespaceEnabled = pointer.From(systemAccount.StorageAccountHnsEnabled)
				region.SystemCreatedStorageAccountName = pointer.From(systemAccount.StorageAccountName)

				if systemAccount.ArmResourceId != nil {
					storageAccountId, err := commonids.ParseStorageAccountID(pointer.From(systemAccount.ArmResourceId.ResourceId))
					if err != nil {
						return make([]ReplicationRegion, 0), err
					}
					region.SystemCreatedStorageAccountId = storageAccountId.ID()
				}
			}
		}

		if acr := pointer.From(item.AcrDetails); len(acr) > 0 {
			if systemAcr := acr[0].SystemCreatedAcrAccount; systemAcr != nil {
				region.SystemCreatedContainerRegistryName = pointer.From(systemAcr.AcrAccountName)

				if systemAcr.ArmResourceId != nil {
					containerRegistryId, err := registries.ParseRegistryID(pointer.From(systemAcr.ArmResourceId.ResourceId))
					if err != nil {
						return make([]ReplicationRegion, 0), err
					}
					region.SystemCreatedAcrId = containerRegistryId.ID()
				}
			}
		}

		result = append(result, region)
	}

	return result, nil
}
