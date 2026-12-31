// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cdn_frontdoor_edge_action_default_version

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/edgeactionversions"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

//go:generate go run ../../../../tools/generator-tests resourceidentity -parent-id "cdn_frontdoor_edge_action_id"

// Resource manages which Edge Action Version is the default version of an Edge Action. The API has no endpoint
// of its own for this, so the resource uses the ID of the Edge Action and changes the default with `swapDefault`.
type Resource struct{}

var (
	_ sdk.ResourceWithIdentityTypeOverride = Resource{}
	_ sdk.ResourceWithUpdate               = Resource{}
	_ sdk.ResourceWithCustomizeDiff        = Resource{}
)

func (Resource) ResourceType() string {
	return "azurerm_cdn_frontdoor_edge_action_default_version"
}

func (Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return edgeactionversions.ValidateEdgeActionID
}

func (Resource) Identity() resourceids.ResourceId {
	return &edgeactionversions.EdgeActionId{}
}

func (Resource) IdentityType() pluginsdk.ResourceTypeForIdentity {
	return pluginsdk.ResourceTypeForIdentityVirtual
}
