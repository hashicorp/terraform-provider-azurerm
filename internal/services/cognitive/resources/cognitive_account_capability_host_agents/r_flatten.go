// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitive_account_capability_host_agents

import (
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/accountcapabilityhost"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/accountconnectionresource"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) flatten(metadata sdk.ResourceMetaData, id *accountcapabilityhost.CapabilityHostId, model *accountcapabilityhost.CapabilityHost) error {
	state := CognitiveAccountCapabilityHostAgentsModel{
		CognitiveAccountID: accountcapabilityhost.NewAccountID(id.SubscriptionId, id.ResourceGroupName, id.AccountName).ID(),
	}

	if model != nil {
		props := model.Properties

		state.AiServicesConnectionID = flattenConnectionID(*id, props.AiServicesConnections)
		state.Description = pointer.From(props.Description)
		state.StorageConnectionID = flattenConnectionID(*id, props.StorageConnections)
		state.ThreadStorageConnectionID = flattenConnectionID(*id, props.ThreadStorageConnections)
		state.VectorStoreConnectionID = flattenConnectionID(*id, props.VectorStoreConnections)

		if v := pointer.From(props.CustomerSubnet); v != "" {
			subnetID, err := commonids.ParseSubnetIDInsensitively(v)
			if err != nil {
				return err
			}
			state.SubnetID = subnetID.ID()
		}
	}

	if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, id); err != nil {
		return err
	}

	return metadata.Encode(&state)
}

func flattenConnectionID(id accountcapabilityhost.CapabilityHostId, input *[]string) string {
	if input == nil || len(*input) == 0 {
		return ""
	}

	return accountconnectionresource.NewConnectionID(id.SubscriptionId, id.ResourceGroupName, id.AccountName, (*input)[0]).ID()
}
