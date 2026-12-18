// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_mover_target_endpoint

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/storagemover/2025-07-01/endpoints"
	"github.com/hashicorp/go-azure-sdk/resource-manager/storagemover/2025-07-01/storagemovers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) flatten(metadata sdk.ResourceMetaData, id *endpoints.EndpointId, model *endpoints.Endpoint) error {
	if err := r.checkEndpointType(*id, model); err != nil {
		return err
	}

	state := StorageMoverTargetEndpointModel{
		Name:           id.EndpointName,
		StorageMoverId: storagemovers.NewStorageMoverID(id.SubscriptionId, id.ResourceGroupName, id.StorageMoverName).ID(),
	}

	if model != nil {
		if v, ok := model.Properties.(endpoints.AzureStorageBlobContainerEndpointProperties); ok {
			state.StorageContainerName = v.BlobContainerName
			state.StorageAccountId = v.StorageAccountResourceId

			state.Description = pointer.From(v.Description)
		}
	}

	if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, id); err != nil {
		return err
	}

	return metadata.Encode(&state)
}

func (r Resource) checkEndpointType(id endpoints.EndpointId, model *endpoints.Endpoint) error {
	if model == nil {
		return fmt.Errorf("retrieving %s: `model` was nil", id)
	}
	if _, ok := model.Properties.(endpoints.AzureStorageBlobContainerEndpointProperties); !ok {
		return fmt.Errorf("retrieving %s: expected a Blob Container endpoint, got %T", id, model.Properties)
	}
	return nil
}
