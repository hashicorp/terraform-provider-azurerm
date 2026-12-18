// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_share_file

import (
	"time"

	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/jackofallops/giovanni/storage/2023-11-03/file/files"
)

func storageShareFileSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name (or path) of the File that should be created within this File Share.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
		},

		"storage_share_url": {
			Description:  "The Storage Share URL in which this file will be placed into.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.StorageShareDataPlaneID,
		},

		"path": {
			Description:  "The Storage Share directory that you would like the file placed into.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			Default:      "",
			ValidateFunc: validate.StorageShareDirectoryName,
		},

		"content_type": {
			Description: "The content type of the share file.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Default:     "application/octet-stream",
		},

		"content_encoding": {
			Description:  "Which content encodings have been applied to the file.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"content_md5": {
			Description:  "The MD5 sum of the file contents.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"content_disposition": {
			Description:  "Sets the file's Content-Disposition header.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"source": {
			Description:   "An absolute path to a file on the local system.",
			Type:          pluginsdk.TypeString,
			Optional:      true,
			ForceNew:      true,
			ValidateFunc:  validation.StringIsNotEmpty,
			ConflictsWith: []string{"source_content"},
		},

		"source_content": {
			Description:   "The content for this file specified inline.",
			Type:          pluginsdk.TypeString,
			Optional:      true,
			ForceNew:      true,
			ValidateFunc:  validation.StringIsNotEmpty,
			ConflictsWith: []string{"source"},
		},

		"content_length": {
			Description: "The length in bytes of the file content.",
			Type:        pluginsdk.TypeInt,
			Computed:    true,
		},

		"metadata": helpers.MetaDataSchema(),
	}
}

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages a File within an Azure Storage File Share.",
		Create:      resourceStorageShareFileCreate,
		Read:        resourceStorageShareFileRead,
		Update:      resourceStorageShareFileUpdate,
		Delete:      resourceStorageShareFileDelete,

		Importer: helpers.ImporterValidatingStorageResourceId(func(id, storageDomainSuffix string) error {
			_, err := files.ParseFileID(id, storageDomainSuffix)
			return err
		}),

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(storageShareFileSchema),
	}
}
