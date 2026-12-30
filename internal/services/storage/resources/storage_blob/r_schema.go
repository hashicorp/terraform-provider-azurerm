// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_blob

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/jackofallops/giovanni/storage/2023-11-03/blob/blobs"
)

func storageBlobSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the storage blob.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"storage_container_id": {
			Description: "The ID of the Storage Container in which this blob should be created.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
		},

		"type": {
			Description: "The type of the storage blob to be created.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringInSlice([]string{
				"Append",
				"Block",
				"Page",
			}, false),
		},

		"size": {
			Description:  "Used only for `page` blobs to specify the size in bytes of the blob to be created.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			ForceNew:     true,
			Default:      0,
			ValidateFunc: validation.IntDivisibleBy(512),
		},

		"access_tier": {
			Description: "The access tier of the storage blob.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Computed:    true, // azignore:AZS007 - pre-existing violation
			ValidateFunc: validation.StringInSlice([]string{
				string(blobs.Archive),
				string(blobs.Cool),
				string(blobs.Hot),
			}, false),
		},

		"content_type": {
			Description: "The content type of the storage blob. Cannot be defined if `source_uri` is defined.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Default:     "application/octet-stream",
		},

		"cache_control": {
			Description: "Controls the [cache control header](https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers/Cache-Control) content of the response when blob is requested.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
		},

		"encryption_scope": {
			Description:  "The encryption scope to use for this blob.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validate.StorageEncryptionScopeName,
		},

		"source": {
			Description:   "An absolute path to a file on the local system. This field cannot be specified for Append blobs and cannot be specified if `source_content` or `source_uri` is specified.",
			Type:          pluginsdk.TypeString,
			Optional:      true,
			ForceNew:      true,
			ConflictsWith: []string{"source_uri", "source_content"},
		},

		"source_content": {
			Description:   "The content for this blob which should be defined inline. This field can only be specified for Block blobs and cannot be specified if `source` or `source_uri` is specified.",
			Type:          pluginsdk.TypeString,
			Optional:      true,
			ForceNew:      true,
			ConflictsWith: []string{"source", "source_uri"},
		},

		"source_uri": {
			Description:   "The URI of an existing blob, or a file in the Azure File service, to use as the source contents for the blob to be created. This field cannot be specified for Append blobs and cannot be specified if `source` or `source_content` is specified.",
			Type:          pluginsdk.TypeString,
			Optional:      true,
			ForceNew:      true,
			ConflictsWith: []string{"source", "source_content"},
		},

		"content_md5": {
			Description:   "The MD5 sum of the blob contents. Cannot be defined if `source_uri` is defined, or if blob type is Append or Page.",
			Type:          pluginsdk.TypeString,
			Optional:      true,
			ForceNew:      true,
			ConflictsWith: []string{"source_uri"},
		},

		"url": {
			Description: "The URL of the blob.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"parallelism": {
			Description: "The number of workers per CPU core to run for concurrent uploads.",
			// TODO: @tombuildsstuff - a note this only works for Page blobs
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			ForceNew:     true,
			Default:      8,
			ValidateFunc: validation.IntAtLeast(1),
		},

		"metadata": helpers.MetaDataComputedSchema(),
	}
}
