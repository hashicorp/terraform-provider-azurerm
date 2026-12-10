// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package netapp_pool

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/netapp/2026-05-01/capacitypools"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	netappclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/netapp/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/netapp/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing NetApp Pool.",
		Read:        dataSourceNetAppPoolRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the NetApp Pool.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.PoolName,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"account_name": {
					Description:  "The name of the NetApp account where the NetApp pool exists.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.AccountName,
				},

				"service_level": {
					Description: "The service level of the file system.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"size_in_tb": {
					Description: "Provisioned size of the pool in TB.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"encryption_type": {
					Description: "The encryption type of the pool.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"cool_access_enabled": {
					Description: "Whether the NetApp Pool can hold cool access enabled volumes.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"custom_throughput_mibps": {
					Description: "The custom throughput for the pool in MiB/s.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},
			}
		}),
	}
}

func dataSourceNetAppPoolRead(d *pluginsdk.ResourceData, meta any) error {
	client := netappclient.From(meta).PoolClient
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	subscriptionId := account.From(meta).SubscriptionId
	id := capacitypools.NewCapacityPoolID(subscriptionId, d.Get("resource_group_name").(string), d.Get("account_name").(string), d.Get("name").(string))
	resp, err := client.PoolsGet(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())
	d.Set("name", id.CapacityPoolName)
	d.Set("account_name", id.NetAppAccountName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.Normalize(model.Location))

		props := model.Properties
		d.Set("service_level", string(props.ServiceLevel))
		d.Set("size_in_tb", props.Size/1099511627776)
		d.Set("encryption_type", pointer.FromEnum(props.EncryptionType))
		d.Set("cool_access_enabled", pointer.From(props.CoolAccess))
		d.Set("custom_throughput_mibps", int(pointer.From(props.CustomThroughputMibps)))
	}

	return nil
}
