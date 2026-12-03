// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_data_lake_gen2_path

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func storageDataLakeGen2PathSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"storage_account_id": {
			Description:  "The ID of the Storage Account in which the Data Lake Gen2 File System should exist.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: commonids.ValidateStorageAccountID,
		},

		"filesystem_name": {
			Description:  "The name of the Data Lake Gen2 File System which should be created within the Storage Account.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: helpers.ValidateStorageDataLakeGen2FileSystemName,
		},

		"path": {
			Description: "The path which should be created within the Data Lake Gen2 File System in the Storage Account.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true, // TODO handle rename
		},

		"resource": {
			Description:  "The type for path to create.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringInSlice([]string{"directory"}, false),
		},

		"owner": {
			Description:  "The Object ID of the Azure Active Directory User to make the owning user.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Computed:     true, // azignore:AZS007 - pre-existing violation
			ValidateFunc: validation.Any(validation.IsUUID, validation.StringInSlice([]string{"$superuser"}, false)),
		},

		"group": {
			Description:  "The Object ID of the Azure Active Directory Group to make the owning group.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Computed:     true, // azignore:AZS007 - pre-existing violation
			ValidateFunc: validation.Any(validation.IsUUID, validation.StringInSlice([]string{"$superuser"}, false)),
		},

		"ace": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			Computed: true, // azignore:AZS007 - pre-existing violation
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"scope": {
						Description:  "Whether the ACE represents an `access` entry or a `default` entry.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      "access",
						ValidateFunc: validation.StringInSlice([]string{"default", "access"}, false),
					},
					"type": {
						Description:  "The type of entry.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice([]string{"user", "group", "mask", "other"}, false),
					},
					"id": {
						Description:  "The Object ID of the Azure Active Directory User or Group that the entry relates to. Only valid for `user` or `group` entries.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.IsUUID,
					},
					"permissions": {
						Description:  "The permissions for the entry in `rwx` form. For example, `rwx` gives full permissions but `r--` only gives read permissions.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validate.ADLSAccessControlPermissions,
					},
				},
			},
		},
	}
}
