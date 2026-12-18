// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitive_account_project_capability_host_agents

import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/projectcapabilityhost"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

var (
	_ sdk.Resource                  = Resource{}
	_ sdk.ResourceWithCustomizeDiff = Resource{}
)

type Resource struct{}

func (r Resource) ResourceType() string {
	return "azurerm_cognitive_account_project_capability_host_agents"
}

func (r Resource) Description() string {
	return "Manages a Cognitive Services (Microsoft Foundry) Account Project Capability Host of kind `Agents`, which defines the resources Foundry Agent Service uses to store agent data for a Project."
}

func (r Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return projectcapabilityhost.ValidateProjectCapabilityHostID
}
