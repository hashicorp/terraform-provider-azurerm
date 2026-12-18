// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package netapp_snapshot

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/netapp/2026-05-01/snapshots"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	netappclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/netapp/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/netapp/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing NetApp Snapshot.",
		Read:        dataSourceNetAppSnapshotRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the NetApp Snapshot.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.SnapshotName,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"account_name": {
					Description:  "The name of the NetApp Account where the NetApp Pool exists.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.AccountName,
				},

				"pool_name": {
					Description:  "The name of the NetApp Pool where the NetApp Volume exists.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.PoolName,
				},

				"volume_name": {
					Description:  "The name of the NetApp Volume where the NetApp Snapshot exists.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.VolumeName,
				},
			}
		}),
	}
}

func dataSourceNetAppSnapshotRead(d *pluginsdk.ResourceData, meta any) error {
	client := netappclient.From(meta).SnapshotClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := snapshots.NewSnapshotID(subscriptionId, d.Get("resource_group_name").(string), d.Get("account_name").(string), d.Get("pool_name").(string), d.Get("volume_name").(string), d.Get("name").(string))
	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())
	d.Set("name", id.SnapshotName)
	d.Set("resource_group_name", id.ResourceGroupName)
	d.Set("account_name", id.NetAppAccountName)
	d.Set("pool_name", id.CapacityPoolName)
	d.Set("volume_name", id.VolumeName)

	if model := resp.Model; model != nil {
		d.Set("location", location.NormalizeNilable(&model.Location))
	}

	return nil
}
