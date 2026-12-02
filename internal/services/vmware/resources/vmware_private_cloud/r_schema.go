// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package vmware_private_cloud

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func vmwarePrivateCloudSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name which should be used for this Azure VMware Solution Private Cloud.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"location": commonschema.Location(),

		"sku_name": {
			Description: "The Name of the SKU used for this Azure VMware Solution Private Cloud.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringInSlice([]string{
				"av20",
				"av36",
				"av36t",
				"av36p",
				"av36pt",
				"av48",
				"av48t",
				"av52",
				"av52t",
				"av64",
			}, false),
		},

		"management_cluster": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"size": {
						Description:  "The size of the management cluster. This field can not be updated with `internet_connection_enabled` together.",
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IntBetween(3, 16),
					},

					"hosts": {
						Description: "A list of hosts in the management cluster.",
						Type:        pluginsdk.TypeList,
						Computed:    true,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},

					"id": {
						Description: "The ID of the management cluster.",
						Type:        pluginsdk.TypeInt,
						Computed:    true,
					},
				},
			},
		},

		"network_subnet_cidr": {
			Description:  "The subnet which should be unique across Virtual Network in your subscription as well as on-premises.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.IsCIDR,
		},

		"internet_connection_enabled": {
			Description: "Whether the Azure VMware Solution Private Cloud should be connected to the internet. This field can not be updated with `management_cluster[0].size` together.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"nsxt_password": {
			Description:  "The password of the VMware NSX Manager cloudadmin.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			Sensitive:    true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"vcenter_password": {
			Description:  "The password of the VMware vCenter Server cloudadmin.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			Sensitive:    true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"circuit": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"express_route_id": {
						Description: "The ID of the ExpressRoute Circuit.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"express_route_private_peering_id": {
						Description: "The ID of the ExpressRoute Circuit private peering.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"primary_subnet_cidr": {
						Description: "The CIDR of the primary subnet.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"secondary_subnet_cidr": {
						Description: "The CIDR of the secondary subnet.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"hcx_cloud_manager_endpoint": {
			Description: "The endpoint for the VMware HCX Cloud Manager.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"management_subnet_cidr": {
			Description: "The network used to access VMware vCenter Server and NSX Manager.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"nsxt_certificate_thumbprint": {
			Description: "The thumbprint of the VMware NSX Manager SSL certificate.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"nsxt_manager_endpoint": {
			Description: "The endpoint for the VMware NSX Manager.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"provisioning_subnet_cidr": {
			Description: "The network which is used for Virtual Machine cold migration, cloning, and snapshot migration.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"vcenter_certificate_thumbprint": {
			Description: "The thumbprint of the VMware vCenter Server SSL certificate.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"vcsa_endpoint": {
			Description: "The endpoint for VMware vCenter Server Appliance.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"vmotion_subnet_cidr": {
			Description: "The network which is used for live migration of Virtual Machines.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"tags": commonschema.Tags(),
	}
}
