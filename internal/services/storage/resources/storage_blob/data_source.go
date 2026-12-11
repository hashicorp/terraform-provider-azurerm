// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_blob

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	clientsaccount "github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	storageclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
	"github.com/jackofallops/giovanni/storage/2023-11-03/blob/accounts"
	"github.com/jackofallops/giovanni/storage/2023-11-03/blob/blobs"
)

// Referencing the list from: https://registry.terraform.io/providers/hashicorp/aws/latest/docs/data-sources/s3_object
var HumanReadableContentTypes = map[string][]string{
	"text":        {},
	"application": {"json", "ld+json", "x-httpd-php", "xhtml+xml", "x-csh", "x-sh", "xml", "atom+xml", "x-sql", "yaml"},
}

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Storage Blob.",
		Read:        dataSourceStorageBlobRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		Schema: map[string]*pluginsdk.Schema{
			"name": {
				Description: "The name of the Blob.",
				Type:        pluginsdk.TypeString,
				Required:    true,
			},

			"storage_container_id": {
				Description: "The ID of the Storage Container where the Blob exists.",
				Type:        pluginsdk.TypeString,
				Required:    true,
			},

			"is_content_sensitive": {
				Type:     pluginsdk.TypeBool,
				Optional: true,
			},

			"type": {
				Description: "The type of the storage blob.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"access_tier": {
				Description: "The access tier of the storage blob.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"content_type": {
				Description: "The content type of the storage blob.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"content_md5": {
				Description: "The MD5 sum of the blob contents.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"cache_control": {
				Description: "The cache control directive that is set on the blob.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"encryption_scope": {
				Description: "The encryption scope for this blob.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"source_uri": {
				Description: "The source URI used to copy the blob, if it was created from another blob.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"url": {
				Description: "The URL of the storage blob.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"content": {
				Type:     pluginsdk.TypeString,
				Computed: true,
			},

			"sensitive_content": {
				Type:      pluginsdk.TypeString,
				Computed:  true,
				Sensitive: true,
			},

			"metadata": helpers.MetaDataComputedSchema(),
		},
	}
}

func dataSourceStorageBlobRead(d *pluginsdk.ResourceData, meta any) error {
	storageClient := storageclient.From(meta)
	subscriptionId := clientsaccount.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForCreate(meta, d)
	defer cancel()

	name := d.Get("name").(string)

	var accountName string
	var containerName string
	var account *storageclient.AccountDetails
	var err error

	containerIdStr := d.Get("storage_container_id").(string)
	containerId, err := commonids.ParseStorageContainerID(containerIdStr)
	if err != nil {
		return err
	}
	accountName = containerId.StorageAccountName
	containerName = containerId.ContainerName
	account, err = storageClient.GetAccount(ctx, commonids.NewStorageAccountID(containerId.SubscriptionId, containerId.ResourceGroupName, containerId.StorageAccountName))
	if err != nil {
		return fmt.Errorf("retrieving Account %q for Blob %q (Container %q): %+v", accountName, name, containerName, err)
	}

	if account == nil {
		return fmt.Errorf("locating Storage Account %q", accountName)
	}

	blobsClient, err := storageClient.BlobsDataPlaneClient(ctx, *account, storageClient.DataPlaneOperationSupportingAnyAuthMethod())
	if err != nil {
		return fmt.Errorf("building Blobs Client: %+v", err)
	}

	blobEndpoint, err := account.DataPlaneEndpoint(storageclient.EndpointTypeBlob)
	if err != nil {
		return fmt.Errorf("retrieving the blob data plane endpoint: %+v", err)
	}

	accountId, err := accounts.ParseAccountID(*blobEndpoint, storageClient.StorageDomainSuffix)
	if err != nil {
		return err
	}

	id := blobs.NewBlobID(*accountId, containerName, name)

	input := blobs.GetPropertiesInput{}
	props, err := blobsClient.GetProperties(ctx, containerName, name, input)
	if err != nil {
		if response.WasNotFound(props.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving properties for %s: %+v", id, err)
	}

	d.Set("name", name)
	d.Set("storage_container_id", commonids.NewStorageContainerID(subscriptionId, account.StorageAccountId.ResourceGroupName, accountName, containerName).ID())

	d.Set("access_tier", string(props.AccessTier))
	d.Set("content_type", props.ContentType)
	d.Set("cache_control", props.CacheControl)

	contentType, _, _ := strings.Cut(props.ContentType, ";")
	if typ, subtyp, ok := strings.Cut(strings.TrimSpace(contentType), "/"); ok {
		if subtypes, ok := HumanReadableContentTypes[strings.ToLower(typ)]; ok {
			if props.AccessTier != blobs.Archive && (slices.Contains(subtypes, strings.ToLower(subtyp)) || len(subtypes) == 0) {
				// Populate the human readable content.
				resp, err := blobsClient.Get(ctx, containerName, name, blobs.GetInput{})
				if err != nil {
					return fmt.Errorf("retrieving content for %s: %v", id, err)
				}
				var content string
				if rawContent := resp.Contents; rawContent != nil {
					content = string(*rawContent)
				}
				if d.Get("is_content_sensitive").(bool) {
					d.Set("content", "")
					d.Set("sensitive_content", content)
				} else {
					d.Set("content", content)
					d.Set("sensitive_content", "")
				}
			}
		}
	}

	// Set the ContentMD5 value to md5 hash in hex
	contentMD5 := ""
	if props.ContentMD5 != "" {
		contentMD5, err = helpers.ConvertBase64ToHexEncoding(props.ContentMD5)
		if err != nil {
			return fmt.Errorf("in converting hex to base64 encoding for content_md5: %+v", err)
		}
	}
	d.Set("content_md5", contentMD5)
	d.Set("encryption_scope", props.EncryptionScope)
	d.Set("source_uri", props.CopySource)

	d.Set("type", strings.TrimSuffix(string(props.BlobType), "Blob"))

	d.SetId(id.ID())

	d.Set("url", id.ID())

	if err := d.Set("metadata", helpers.FlattenMetaData(props.MetaData)); err != nil {
		return fmt.Errorf("setting `metadata`: %+v", err)
	}

	return nil
}
