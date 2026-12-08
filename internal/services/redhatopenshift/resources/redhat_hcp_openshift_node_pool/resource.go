// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_node_pool

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/nodepools"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

var (
	_ sdk.ResourceWithUpdate        = Resource{}
	_ sdk.ResourceWithIdentity      = Resource{}
	_ sdk.ResourceWithCustomizeDiff = Resource{}
)

type Resource struct{}

func (r Resource) ResourceType() string {
	return "azurerm_redhat_hcp_openshift_node_pool"
}

func (r Resource) Description() string {
	return "Manages an Azure Red Hat OpenShift with Hosted Control Planes Node Pool."
}

func (r Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return nodepools.ValidateNodePoolID
}

func (r Resource) Identity() resourceids.ResourceId {
	return &nodepools.NodePoolId{}
}
