// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

//go:generate go run ../../../../tools/generator-tests resourceidentity -properties "name" -compare-values "subscription_id:redhat_hcp_openshift_cluster_id,resource_group_name:redhat_hcp_openshift_cluster_id,hcp_open_shift_cluster_name:redhat_hcp_openshift_cluster_id"

package redhat_hcp_openshift_external_auth

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/externalauths"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

var (
	_ sdk.ResourceWithCustomizeDiff = Resource{}
	_ sdk.ResourceWithUpdate        = Resource{}
	_ sdk.ResourceWithIdentity      = Resource{}
)

type Resource struct{}

func (r Resource) ResourceType() string {
	return "azurerm_redhat_hcp_openshift_external_auth"
}

func (r Resource) Description() string {
	return "Manages an Azure Red Hat OpenShift with Hosted Control Planes External Auth."
}

func (r Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return externalauths.ValidateExternalAuthID
}

func (r Resource) Identity() resourceids.ResourceId {
	return &externalauths.ExternalAuthId{}
}
