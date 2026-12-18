// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_share

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/jackofallops/giovanni/storage/2023-11-03/file/shares"
)

func storageShareSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the share.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.StorageShareName,
		},

		"storage_account_id": {
			Description:  "The ID of the Storage Account in which to create the share.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: commonids.ValidateStorageAccountID,
		},

		"quota": {
			Description:  "The maximum size of the share, in gigabytes.",
			Type:         pluginsdk.TypeInt,
			Required:     true,
			ValidateFunc: validation.IntBetween(1, 102400),
		},

		"metadata": helpers.MetaDataComputedSchema(),

		"enabled_protocol": {
			Description: "The protocol used for the share. The `SMB` indicates the share can be accessed by SMBv3.0, SMBv2.1 and REST. The `NFS` indicates the share can be accessed by NFSv4.1.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			ForceNew:    true,
			Default:     string(shares.SMB),
			ValidateFunc: validation.StringInSlice([]string{
				string(shares.SMB),
				string(shares.NFS),
			}, false),
		},

		"acl": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"id": {
						Description:  "The ID which should be used for this Shared Identifier.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringLenBetween(1, 64),
					},
					"access_policy": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"start": {
									Description:  "The time at which this Access Policy should be valid from, in RFC3339 format.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ValidateFunc: validation.IsRFC3339Time,
								},
								"expiry": {
									Description:  "The time at which this Access Policy should be valid until, in RFC3339 format.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ValidateFunc: validation.IsRFC3339Time,
								},
								"permissions": {
									Description:  "The permissions which should be associated with this Shared Identifier.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},
							},
						},
					},
				},
			},
		},

		"url": {
			Description: "The URL of the File Share.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"access_tier": {
			Description: "The access tier of the File Share.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Computed:    true, // azignore:AZS007 - pre-existing violation
			ValidateFunc: validation.StringInSlice(
				[]string{
					string(shares.PremiumAccessTier),
					string(shares.HotAccessTier),
					string(shares.CoolAccessTier),
					string(shares.TransactionOptimizedAccessTier),
				}, false,
			),
		},

		"rbac_scope_id": {
			Description: "The ID that is supposed to be used as the `scope` of an `azurerm_role_assignment` for this File Share.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}
