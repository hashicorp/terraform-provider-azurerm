// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ip_group

import (
	"errors"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/azurefirewalls"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/firewallpolicies"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/ipgroups"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	networkclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing IP Group.",
		Read:        dataSourceIpGroupRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of the IP Group.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"cidrs": {
					Description: "A list of CIDRs or IP addresses.",
					Type:        pluginsdk.TypeSet,
					Computed:    true,
					Set:         pluginsdk.HashString,
					Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
				},

				"firewall_ids": {
					Description: "A list of Firewall IDs.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"firewall_policy_ids": {
					Description: "A list of Firewall Policy IDs.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceIpGroupRead(d *pluginsdk.ResourceData, meta any) error {
	client := networkclient.From(meta).IPGroups
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := ipgroups.NewIPGroupID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id, ipgroups.DefaultGetOperationOptions())
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.IpGroupName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.NormalizeNilable(model.Location))
		if props := model.Properties; props != nil {
			if props.IPAddresses == nil {
				return errors.New("list of ipAddresses returned is nil")
			}
			if err := d.Set("cidrs", props.IPAddresses); err != nil {
				return fmt.Errorf("setting `cidrs`: %+v", err)
			}

			firewallIDs := make([]string, 0)
			for _, idStr := range getIds(props.Firewalls) {
				firewallID, err := azurefirewalls.ParseAzureFirewallIDInsensitively(idStr)
				if err != nil {
					return err
				}
				firewallIDs = append(firewallIDs, firewallID.ID())
			}
			d.Set("firewall_ids", firewallIDs)

			firewallPolicyIDs := make([]string, 0)
			for _, idStr := range getIds(props.FirewallPolicies) {
				policyID, err := firewallpolicies.ParseFirewallPolicyIDInsensitively(idStr)
				if err != nil {
					return err
				}
				firewallPolicyIDs = append(firewallPolicyIDs, policyID.ID())
			}
			d.Set("firewall_policy_ids", firewallPolicyIDs)
		}
		return tags.FlattenAndSet(d, model.Tags)
	}
	return nil
}
