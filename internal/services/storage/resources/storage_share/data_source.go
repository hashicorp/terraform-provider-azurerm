// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_share

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/storage/2025-08-01/fileshares"
	storageclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing File Share.",
		Read:        dataSourceStorageShareRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of the share.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"storage_account_id": {
					Description:  "The ID of the Storage Account in which the share exists.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: commonids.ValidateStorageAccountID,
				},

				"metadata": helpers.MetaDataComputedSchema(),

				"acl": {
					Type:     pluginsdk.TypeList,
					Optional: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"id": {
								Description: "The ID which should be used for this Shared Identifier.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"access_policy": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"start": {
											Description: "The time at which this Access Policy is valid from.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
										"expiry": {
											Description: "The time at which this Access Policy is valid until.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
										"permissions": {
											Description: "The permissions which should be associated with this Shared Identifier.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
									},
								},
							},
						},
					},
				},

				"quota": {
					Description: "The quota of the File Share in GB.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"rbac_scope_id": {
					Description: "The ID that is supposed to be used as the `scope` of an `azurerm_role_assignment` for this File Share.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
			}
		}),
	}
}

func dataSourceStorageShareRead(d *pluginsdk.ResourceData, meta any) error {
	sharesClient := storageclient.From(meta).ResourceManager.FileShares
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	shareName := d.Get("name").(string)

	accountId, err := commonids.ParseStorageAccountID(d.Get("storage_account_id").(string))
	if err != nil {
		return err
	}

	id := fileshares.NewShareID(accountId.SubscriptionId, accountId.ResourceGroupName, accountId.StorageAccountName, shareName)

	share, err := sharesClient.Get(ctx, id, fileshares.DefaultGetOperationOptions())
	if err != nil {
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.Set("name", shareName)
	d.Set("storage_account_id", accountId.ID())

	if model := share.Model; model != nil {
		if props := model.Properties; props != nil {
			d.Set("quota", props.ShareQuota)
			d.Set("acl", flattenStorageShareACLs(pointer.From(props.SignedIdentifiers)))
			d.Set("metadata", helpers.FlattenMetaData(pointer.From(props.Metadata)))
		}
	}

	d.Set("rbac_scope_id", parse.NewStorageShareResourceManagerID(id.SubscriptionId, id.ResourceGroupName, id.StorageAccountName, "default", id.ShareName).ID())

	d.SetId(id.ID())

	return nil
}
