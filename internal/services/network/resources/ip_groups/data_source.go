// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ip_groups

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	networkclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about existing IP Groups.",
		Read:        dataSourceIpGroupsRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(10 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "A substring to match some number of IP Groups.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"ids": {
					Description: "A list of IP Group IDs.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
				},

				"names": {
					Description: "A list of IP Group Names.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceIpGroupsRead(d *pluginsdk.ResourceData, meta any) error {
	client := networkclient.From(meta).IPGroups
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := commonids.NewResourceGroupID(subscriptionId, d.Get("resource_group_name").(string))

	resp, err := client.ListByResourceGroup(ctx, id)
	if err != nil {
		return fmt.Errorf("listing IP groups: %+v", err)
	}

	names := []string{}
	ids := []string{}

	if model := resp.Model; model != nil {
		for _, group := range *model {
			if group.Name != nil && strings.Contains(*group.Name, d.Get("name").(string)) {
				names = append(names, *group.Name)
				ids = append(ids, *group.Id)
			}
		}
	}

	slices.Sort(names)
	slices.Sort(ids)

	d.SetId(id.ID())

	if err = d.Set("names", names); err != nil {
		return fmt.Errorf("setting names: %+v", err)
	}

	if err = d.Set("ids", ids); err != nil {
		return fmt.Errorf("setting ids: %+v", err)
	}

	return nil
}
