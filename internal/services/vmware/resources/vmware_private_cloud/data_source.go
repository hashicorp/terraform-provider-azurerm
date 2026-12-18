// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package vmware_private_cloud

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/vmware/2022-05-01/privateclouds"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	vmwareclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/vmware/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Azure VMware Solution Private Cloud.",
		Read:        dataSourceVmwarePrivateCloudRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of this Azure VMware Solution Private Cloud.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"sku_name": {
					Description: "The Name of the SKU used for this Azure VMware Solution Private Cloud.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"management_cluster": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"size": {
								Description: "The size of the management cluster.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},

							"hosts": {
								Description: "The list of the hosts in the management cluster.",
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
					Description: "The subnet CIDR of the Azure VMware Solution Private Cloud.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"internet_connection_enabled": {
					Description: "Whether the Azure VMware Solution Private Cloud is connected to the internet.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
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

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceVmwarePrivateCloudRead(d *pluginsdk.ResourceData, meta any) error {
	client := vmwareclient.From(meta).PrivateCloudClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	name := d.Get("name").(string)
	resourceGroup := d.Get("resource_group_name").(string)

	id := privateclouds.NewPrivateCloudID(subscriptionId, resourceGroup, name)
	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())
	d.Set("name", id.PrivateCloudName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.NormalizeNilable(model.Location))

		props := model.Properties
		if err := d.Set("management_cluster", flattenPrivateCloudManagementCluster(props.ManagementCluster)); err != nil {
			return fmt.Errorf("setting `management_cluster`: %+v", err)
		}
		d.Set("network_subnet_cidr", props.NetworkBlock)
		if err := d.Set("circuit", flattenPrivateCloudCircuit(props.Circuit)); err != nil {
			return fmt.Errorf("setting `circuit`: %+v", err)
		}

		internetConnectionEnabled := false
		if props.Internet != nil {
			internetConnectionEnabled = *props.Internet == privateclouds.InternetEnumEnabled
		}

		d.Set("internet_connection_enabled", internetConnectionEnabled)
		d.Set("hcx_cloud_manager_endpoint", props.Endpoints.HcxCloudManager)
		d.Set("nsxt_manager_endpoint", props.Endpoints.NsxtManager)
		d.Set("vcsa_endpoint", props.Endpoints.Vcsa)
		d.Set("management_subnet_cidr", props.ManagementNetwork)
		d.Set("nsxt_certificate_thumbprint", props.NsxtCertificateThumbprint)
		d.Set("provisioning_subnet_cidr", props.ProvisioningNetwork)
		d.Set("vcenter_certificate_thumbprint", props.VcenterCertificateThumbprint)
		d.Set("vmotion_subnet_cidr", props.VMotionNetwork)

		d.Set("sku_name", model.Sku.Name)

		if err := tags.FlattenAndSet(d, model.Tags); err != nil {
			return err
		}
	}

	return nil
}
