// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package network_security_group

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/networksecuritygroups"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	networkclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Network Security Group.",
		Read:        dataSourceNetworkSecurityGroupRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The Name of the Network Security Group.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"security_rule": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The name of the security rule.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"description": {
								Description: "The description for this rule.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"protocol": {
								Description: "The network protocol this rule applies to.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"source_port_range": {
								Description: "The Source Port or Range.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"source_port_ranges": {
								Type:     pluginsdk.TypeSet,
								Computed: true,
								Set:      pluginsdk.HashString,
								Elem:     &pluginsdk.Schema{Type: pluginsdk.TypeString},
							},

							"destination_port_range": {
								Description: "The Destination Port or Range.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"destination_port_ranges": {
								Type:     pluginsdk.TypeSet,
								Computed: true,
								Set:      pluginsdk.HashString,
								Elem:     &pluginsdk.Schema{Type: pluginsdk.TypeString},
							},

							"source_address_prefix": {
								Description: "CIDR or source IP range or * to match any IP.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"source_address_prefixes": {
								Description: "A list of CIDRs or source IP ranges.",
								Type:        pluginsdk.TypeSet,
								Computed:    true,
								Set:         pluginsdk.HashString,
								Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
							},

							"source_application_security_group_ids": {
								Description: "A List of source Application Security Group IDs.",
								Type:        pluginsdk.TypeSet,
								Computed:    true,
								Set:         pluginsdk.HashString,
								Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
							},

							"destination_address_prefix": {
								Description: "CIDR or destination IP range or * to match any IP.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"destination_address_prefixes": {
								Description: "A list of CIDRs or destination IP ranges.",
								Type:        pluginsdk.TypeSet,
								Computed:    true,
								Set:         pluginsdk.HashString,
								Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
							},

							"destination_application_security_group_ids": {
								Description: "A List of destination Application Security Group IDs.",
								Type:        pluginsdk.TypeSet,
								Computed:    true,
								Set:         pluginsdk.HashString,
								Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
							},

							"access": {
								Description: "The network traffic access type.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"priority": {
								Description: "The priority of the rule.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},

							"direction": {
								Description: "The direction specifies if rule will be evaluated on incoming or outgoing traffic.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceNetworkSecurityGroupRead(d *pluginsdk.ResourceData, meta any) error {
	client := networkclient.From(meta).NetworkSecurityGroups
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := networksecuritygroups.NewNetworkSecurityGroupID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id, networksecuritygroups.DefaultGetOperationOptions())
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	if resp.Model == nil {
		return fmt.Errorf("retrieving %s: `model` was nil", id)
	}
	d.SetId(id.ID())

	d.Set("name", id.NetworkSecurityGroupName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.NormalizeNilable(model.Location))
		if props := model.Properties; props != nil {
			if err := d.Set("security_rule", flattenNetworkSecurityRules(props.SecurityRules)); err != nil {
				return fmt.Errorf("setting `security_rule`: %+v", err)
			}
		}
		return tags.FlattenAndSet(d, model.Tags)
	}
	return nil
}
