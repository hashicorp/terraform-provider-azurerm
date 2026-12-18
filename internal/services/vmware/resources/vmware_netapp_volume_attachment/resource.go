// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package vmware_netapp_volume_attachment

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/vmware/2022-05-01/datastores"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

//go:generate go run ../../../../tools/generator-tests resourceidentity -resource-name vmware_netapp_volume_attachment -service-package-name vmware -properties "name" -compare-values "subscription_id:vmware_cluster_id,resource_group_name:vmware_cluster_id,private_cloud_name:vmware_cluster_id,cluster_name:vmware_cluster_id" -skip -skip-reason "Skipping as VMware Private Cloud tests fail due to QuotaExceeded: insufficient capacity in the region"

type Resource struct{}

var _ sdk.ResourceWithIdentity = Resource{}

func (Resource) Identity() resourceids.ResourceId {
	return &datastores.DataStoreId{}
}

func (r Resource) ResourceType() string {
	return "azurerm_vmware_netapp_volume_attachment"
}

func (r Resource) Description() string {
	return "Manages an Azure VMware Solution Private Cloud Netapp File Attachment."
}

func (r Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return datastores.ValidateDataStoreID
}
