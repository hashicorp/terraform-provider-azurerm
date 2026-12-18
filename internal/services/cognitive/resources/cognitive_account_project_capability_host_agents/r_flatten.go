// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitive_account_project_capability_host_agents

import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/accountcapabilityhost"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/projectcapabilityhost"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/projectconnectionresource"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
)

func (r Resource) flatten(metadata sdk.ResourceMetaData, projectCapabilityHostID *projectcapabilityhost.ProjectCapabilityHostId, accountCapabilityHostID *accountcapabilityhost.CapabilityHostId, model *projectcapabilityhost.ProjectCapabilityHost) error {
	state := CognitiveAccountProjectCapabilityHostAgentsModel{
		CognitiveAccountProjectID:              projectcapabilityhost.NewProjectID(projectCapabilityHostID.SubscriptionId, projectCapabilityHostID.ResourceGroupName, projectCapabilityHostID.AccountName, projectCapabilityHostID.ProjectName).ID(),
		CognitiveAccountCapabilityHostAgentsID: accountcapabilityhost.NewCapabilityHostID(projectCapabilityHostID.SubscriptionId, projectCapabilityHostID.ResourceGroupName, projectCapabilityHostID.AccountName, accountCapabilityHostID.CapabilityHostName).ID(),
	}

	if model != nil {
		props := model.Properties

		state.AIServicesConnectionID = flattenConnectionID(*projectCapabilityHostID, props.AiServicesConnections)
		state.StorageConnectionID = flattenConnectionID(*projectCapabilityHostID, props.StorageConnections)
		state.ThreadStorageConnectionID = flattenConnectionID(*projectCapabilityHostID, props.ThreadStorageConnections)
		state.VectorStoreConnectionID = flattenConnectionID(*projectCapabilityHostID, props.VectorStoreConnections)
	}

	return metadata.Encode(&state)
}

func flattenConnectionID(id projectcapabilityhost.ProjectCapabilityHostId, input *[]string) string {
	if input == nil || len(*input) == 0 {
		return ""
	}

	return projectconnectionresource.NewProjectConnectionID(id.SubscriptionId, id.ResourceGroupName, id.AccountName, id.ProjectName, (*input)[0]).ID()
}
