// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

//go:generate go run ../../tools/generator-tests resourceidentity -test-expect-non-empty

package redhat_hcp_openshift_cluster

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/hcpopenshiftclusters"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

var (
	_ sdk.ResourceWithCustomizeDiff = Resource{}
	_ sdk.ResourceWithIdentity      = Resource{}
	_ sdk.ResourceWithUpdate        = Resource{}
)

type Resource struct{}

func (r Resource) ResourceType() string {
	return "azurerm_redhat_hcp_openshift_cluster"
}

func (r Resource) Description() string {
	return "Manages an Azure Red Hat OpenShift with Hosted Control Planes Cluster."
}

func (r Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return hcpopenshiftclusters.ValidateHcpOpenShiftClusterID
}

func (r Resource) Identity() resourceids.ResourceId {
	return &hcpopenshiftclusters.HcpOpenShiftClusterId{}
}
