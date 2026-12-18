// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package images

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2022-03-01/images"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	computeclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/compute/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about existing Images within a Resource Group.",
		Read:        dataSourceImagesRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"tags_filter": commonschema.Tags(),

				"images": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The name of the Image.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"location": commonschema.LocationComputed(),

							"zone_resilient": {
								Description: "Whether zone resiliency is enabled.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},

							"os_disk": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"blob_uri": {
											Description: "The URI in Azure storage of the blob used to create the image.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
										"caching": {
											Description: "The caching mode for the OS Disk.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
										"managed_disk_id": {
											Description: "The ID of the Managed Disk used as the OS Disk Image.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
										"os_state": {
											Description: "The State of the OS used in the Image.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
										"os_type": {
											Description: "The type of Operating System used on the OS Disk.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
										"size_gb": {
											Description: "The size of the OS Disk in GB.",
											Type:        pluginsdk.TypeInt,
											Computed:    true,
										},

										"disk_encryption_set_id": {
											Description: "The ID of the Disk Encryption Set used to encrypt this image.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
									},
								},
							},

							"data_disk": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"blob_uri": {
											Description: "The URI in Azure storage of the blob used to create the image.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
										"caching": {
											Description: "The caching mode for the Data Disk.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
										"lun": {
											Description: "The logical unit number of the data disk.",
											Type:        pluginsdk.TypeInt,
											Computed:    true,
										},
										"managed_disk_id": {
											Description: "The ID of the Managed Disk used as the Data Disk Image.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
										"size_gb": {
											Description: "The size of this Data Disk in GB.",
											Type:        pluginsdk.TypeInt,
											Computed:    true,
										},
									},
								},
							},

							"tags": commonschema.TagsDataSource(),
						},
					},
				},
			}
		}),
	}
}

func dataSourceImagesRead(d *pluginsdk.ResourceData, meta any) error {
	client := computeclient.From(meta).ImagesClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	filterTags := tags.Expand(d.Get("tags_filter").(map[string]any))

	resourceGroupId := commonids.NewResourceGroupID(subscriptionId, d.Get("resource_group_name").(string))
	resp, err := client.ListByResourceGroupComplete(ctx, resourceGroupId)
	if err != nil {
		return fmt.Errorf("retrieving Images within %s: %+v", resourceGroupId, err)
	}

	virtualMachineImages := resp.Items
	if filterTags != nil && len(*filterTags) > 0 {
		virtualMachineImages = filterToImagesMatchingTags(virtualMachineImages, *filterTags)
	}
	if len(virtualMachineImages) == 0 {
		return errors.New("no images were found that match the specified tags")
	}
	if err := d.Set("images", flattenImages(virtualMachineImages)); err != nil {
		return fmt.Errorf("setting `images`: %+v", err)
	}

	d.SetId(resourceIdForImagesDataSource(resourceGroupId, *filterTags))

	d.Set("resource_group_name", resourceGroupId.ResourceGroupName)

	return nil
}

func resourceIdForImagesDataSource(resourceGroupId commonids.ResourceGroupId, filterTags map[string]string) string {
	tagKeys := make([]string, 0)
	for key := range filterTags {
		tagKeys = append(tagKeys, key)
	}
	sort.Strings(tagKeys)

	var tagsIdBuilder strings.Builder
	for _, key := range tagKeys {
		value := ""
		if v, ok := filterTags[key]; ok {
			value = v
		}
		fmt.Fprintf(&tagsIdBuilder, "[%s:%s]", key, value)
	}

	tagsId := tagsIdBuilder.String()
	if tagsId == "" {
		tagsId = "[]"
	}

	return fmt.Sprintf("resourceGroups/%s/tags/%s/images", resourceGroupId.ResourceGroupName, tagsId)
}

func flattenImages(input []images.Image) []any {
	output := make([]any, 0)
	for _, item := range input {
		output = append(output, flattenImage(item))
	}
	return output
}

func filterToImagesMatchingTags(input []images.Image, filterTags map[string]string) []images.Image {
	output := make([]images.Image, 0)

	for _, item := range input {
		tagsMatch := true
		if item.Tags == nil {
			tagsMatch = false
		} else {
			for tagKey, tagValue := range filterTags {
				otherVal, exists := (*item.Tags)[tagKey]
				if !exists || tagValue != otherVal {
					tagsMatch = false
					break
				}
			}
		}

		if tagsMatch {
			output = append(output, item)
		}
	}

	return output
}

func flattenImage(input images.Image) map[string]any {
	name := pointer.From(input.Name)

	zoneResilient := false
	osDisk := make([]any, 0)
	dataDisks := make([]any, 0)
	if props := input.Properties; props != nil {
		osDisk = flattenImagesOSDisk(props.StorageProfile)
		dataDisks = flattenImagesDataDisks(props.StorageProfile)

		if props.StorageProfile != nil && props.StorageProfile.ZoneResilient != nil {
			zoneResilient = *props.StorageProfile.ZoneResilient
		}
	}

	return map[string]any{
		"location":       location.Normalize(input.Location),
		"data_disk":      dataDisks,
		"name":           name,
		"os_disk":        osDisk,
		"tags":           tags.Flatten(input.Tags),
		"zone_resilient": zoneResilient,
	}
}

func flattenImagesOSDisk(input *images.ImageStorageProfile) []any {
	output := make([]any, 0)

	if input != nil {
		if v := input.OsDisk; v != nil {
			blobUri := pointer.From(v.BlobUri)
			caching := ""
			if v.Caching != nil {
				caching = string(*v.Caching)
			}
			diskSizeGB := 0
			if v.DiskSizeGB != nil {
				diskSizeGB = int(*v.DiskSizeGB)
			}
			managedDiskId := ""
			if disk := v.ManagedDisk; disk != nil && disk.Id != nil {
				managedDiskId = *disk.Id
			}
			diskEncryptionSetId := ""
			if set := v.DiskEncryptionSet; set != nil && set.Id != nil {
				diskEncryptionSetId = *set.Id
			}
			output = append(output, map[string]any{
				"blob_uri":               blobUri,
				"caching":                caching,
				"managed_disk_id":        managedDiskId,
				"os_type":                string(v.OsType),
				"os_state":               string(v.OsState),
				"size_gb":                diskSizeGB,
				"disk_encryption_set_id": diskEncryptionSetId,
			})
		}
	}

	return output
}

func flattenImagesDataDisks(input *images.ImageStorageProfile) []any {
	output := make([]any, 0)

	if input != nil {
		if v := input.DataDisks; v != nil {
			for _, disk := range *input.DataDisks {
				blobUri := pointer.From(disk.BlobUri)
				caching := ""
				if disk.Caching != nil {
					caching = string(*disk.Caching)
				}
				diskSizeGb := 0
				if disk.DiskSizeGB != nil {
					diskSizeGb = int(*disk.DiskSizeGB)
				}
				managedDiskId := ""
				if disk.ManagedDisk != nil && disk.ManagedDisk.Id != nil {
					managedDiskId = *disk.ManagedDisk.Id
				}
				output = append(output, map[string]any{
					"blob_uri":        blobUri,
					"caching":         caching,
					"lun":             int(disk.Lun),
					"managed_disk_id": managedDiskId,
					"size_gb":         diskSizeGb,
				})
			}
		}
	}

	return output
}
