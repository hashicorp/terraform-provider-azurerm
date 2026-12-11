// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package dev_test_virtual_network

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/devtestlab/2018-09-15/virtualnetworks"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	devtestlabsclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/devtestlabs/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/devtestlabs/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Dev Test Lab Virtual Network.",
		Read:        dataSourceArmDevTestVnetRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Virtual Network.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"lab_name": {
					Description:  "The name of the Dev Test Lab.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.DevTestLabName(),
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"unique_identifier": {
					Description: "The unique immutable identifier of the Virtual Network.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"allowed_subnets": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"allow_public_ip": {
								Description: "Whether this subnet allows public IP addresses.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"lab_subnet_name": {
								Description: "The name of the subnet.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"resource_id": {
								Description: "The resource identifier for the subnet.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"subnet_overrides": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"lab_subnet_name": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},
							"resource_id": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},
							"use_in_vm_creation_permission": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},
							"use_public_ip_address_permission": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},
							"virtual_network_pool_name": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},
						},
					},
				},
			}
		}),
	}
}

func dataSourceArmDevTestVnetRead(d *pluginsdk.ResourceData, meta any) error {
	client := devtestlabsclient.From(meta).VirtualNetworksClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := virtualnetworks.NewVirtualNetworkID(subscriptionId, d.Get("resource_group_name").(string), d.Get("lab_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id, virtualnetworks.GetOperationOptions{})
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("making Read request on %s: %+v", id, err)
	}

	if model := resp.Model; model != nil {
		if model.Id == nil || *model.Id == "" {
			return fmt.Errorf("retrieving %s: `id` was nil or empty", id)
		}

		d.SetId(id.ID())

		props := model.Properties
		if as := props.AllowedSubnets; as != nil {
			if err := d.Set("allowed_subnets", flattenDevTestVirtualNetworkAllowedSubnets(as)); err != nil {
				return fmt.Errorf("setting `allowed_subnets`: %+v", err)
			}
		}
		if so := props.SubnetOverrides; so != nil {
			if err := d.Set("subnet_overrides", flattenDevTestVirtualNetworkSubnetOverrides(so)); err != nil {
				return fmt.Errorf("setting `subnet_overrides`: %+v", err)
			}
		}
		d.Set("unique_identifier", props.UniqueIdentifier)
	}
	return nil
}

func flattenDevTestVirtualNetworkAllowedSubnets(input *[]virtualnetworks.Subnet) []any {
	result := make([]any, 0)

	if input == nil {
		return result
	}

	for _, v := range *input {
		allowedSubnet := make(map[string]any)

		allowedSubnet["allow_public_ip"] = v.AllowPublicIP

		if resourceID := v.ResourceId; resourceID != nil {
			allowedSubnet["resource_id"] = *resourceID
		}

		if labSubnetName := v.LabSubnetName; labSubnetName != nil {
			allowedSubnet["lab_subnet_name"] = *labSubnetName
		}

		result = append(result, allowedSubnet)
	}

	return result
}

func flattenDevTestVirtualNetworkSubnetOverrides(input *[]virtualnetworks.SubnetOverride) []any {
	result := make([]any, 0)

	if input == nil {
		return result
	}

	for _, v := range *input {
		subnetOverride := make(map[string]any)
		if v.LabSubnetName != nil {
			subnetOverride["lab_subnet_name"] = *v.LabSubnetName
		}
		if v.ResourceId != nil {
			subnetOverride["resource_id"] = *v.ResourceId
		}

		subnetOverride["use_public_ip_address_permission"] = v.UsePublicIPAddressPermission
		subnetOverride["use_in_vm_creation_permission"] = v.UseInVMCreationPermission

		if v.VirtualNetworkPoolName != nil {
			subnetOverride["virtual_network_pool_name"] = *v.VirtualNetworkPoolName
		}

		result = append(result, subnetOverride)
	}

	return result
}
