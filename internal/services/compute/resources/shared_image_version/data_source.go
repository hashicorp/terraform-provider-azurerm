// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package shared_image_version

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2023-07-03/galleryimageversions"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	computeclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/compute/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/compute/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/compute/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Version of a Shared Image within a Shared Image Gallery.",
		Read:        dataSourceSharedImageVersionRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Image Version.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.SharedImageVersionName,
				},

				"gallery_name": {
					Description:  "The name of the Shared Image Gallery in which the Shared Image exists.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.SharedImageGalleryName,
				},

				"image_name": {
					Description:  "The name of the Shared Image in which this Version exists.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.SharedImageName,
				},

				"location": commonschema.LocationComputed(),

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"managed_image_id": {
					Description: "The ID of the Managed Image which was the source of this Shared Image Version.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"os_disk_snapshot_id": {
					Description: "The ID of the OS disk snapshot which was the source of this Shared Image Version.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"os_disk_image_size_gb": {
					Description: "The size of the OS disk snapshot (in Gigabytes) which was the source of this Shared Image Version.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"sort_versions_by_semver": {
					Description: "Sort available versions taking SemVer versioning scheme into account.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},

				"target_region": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The Azure Region in which this Image Version exists.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"regional_replica_count": {
								Description: "The number of replicas of the Image Version to be created per region.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},

							"storage_account_type": {
								Description: "The Storage Account type for the image version.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"exclude_from_latest": {
					Description: "Whether this Image Version is excluded from the `latest` filter.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"tags": commonschema.Tags(),
			}
		}),
	}
}

func dataSourceSharedImageVersionRead(d *pluginsdk.ResourceData, meta any) error {
	client := computeclient.From(meta).GalleryImageVersionsClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := galleryimageversions.NewImageVersionID(subscriptionId, d.Get("resource_group_name").(string), d.Get("gallery_name").(string), d.Get("image_name").(string), d.Get("name").(string))
	sortBySemVer := d.Get("sort_versions_by_semver").(bool)

	image, err := obtainImage(client, ctx, id, sortBySemVer)
	if err != nil {
		return err
	}

	name := pointer.From(image.Name)

	exactId := galleryimageversions.NewImageVersionID(subscriptionId, id.ResourceGroupName, id.GalleryName, id.ImageName, name)
	d.SetId(exactId.ID())
	d.Set("name", name)
	d.Set("image_name", id.ImageName)
	d.Set("gallery_name", id.GalleryName)
	d.Set("resource_group_name", id.ResourceGroupName)
	d.Set("sort_versions_by_semver", sortBySemVer)

	d.Set("location", location.Normalize(image.Location))

	if props := image.Properties; props != nil {
		if profile := props.PublishingProfile; profile != nil {
			d.Set("exclude_from_latest", profile.ExcludeFromLatest)

			if err := d.Set("target_region", helpers.FlattenSharedImageVersionDataSourceTargetRegions(profile.TargetRegions)); err != nil {
				return fmt.Errorf("setting `target_region`: %+v", err)
			}
		}

		if source := props.StorageProfile.Source; source != nil {
			d.Set("managed_image_id", source.Id)
			osDiskSnapShotID := ""
			if props.StorageProfile.OsDiskImage != nil && props.StorageProfile.OsDiskImage.Source != nil && props.StorageProfile.OsDiskImage.Source.Id != nil {
				osDiskSnapShotID = *props.StorageProfile.OsDiskImage.Source.Id
			}
			d.Set("os_disk_snapshot_id", osDiskSnapShotID)

			osDiskImageSize := 0
			if props.StorageProfile.OsDiskImage != nil && props.StorageProfile.OsDiskImage.SizeInGB != nil {
				osDiskImageSize = int(*props.StorageProfile.OsDiskImage.SizeInGB)
			}
			d.Set("os_disk_image_size_gb", osDiskImageSize)
		}
		return tags.FlattenAndSet(d, image.Tags)
	}
	return nil
}

func obtainImage(client *galleryimageversions.GalleryImageVersionsClient, ctx context.Context, id galleryimageversions.ImageVersionId, sortBySemVer bool) (*galleryimageversions.GalleryImageVersion, error) {
	galleryImageId := galleryimageversions.NewGalleryImageID(id.SubscriptionId, id.ResourceGroupName, id.GalleryName, id.ImageName)

	notFoundError := fmt.Errorf("a version was not found for %s", galleryImageId)

	switch id.VersionName {
	case "latest":
		resp, err := client.ListByGalleryImageComplete(ctx, galleryImageId)
		if err != nil {
			if response.WasNotFound(resp.LatestHttpResponse) {
				return nil, notFoundError
			}
			return nil, fmt.Errorf("retrieving `latest` versions for %s: %+v", galleryImageId, err)
		}

		images := resp.Items

		// the last image in the list is the latest version
		if len(images) > 0 {
			if sortBySemVer {
				var errs []error
				images, errs = helpers.SortSharedImageVersions(images)
				if len(errs) > 0 {
					return nil, fmt.Errorf("parsing version(s): %v", errs)
				}
			}

			for i := len(images) - 1; i >= 0; i-- {
				if prop := images[i].Properties; prop == nil || prop.PublishingProfile == nil || prop.PublishingProfile.ExcludeFromLatest == nil || !*prop.PublishingProfile.ExcludeFromLatest {
					return &images[i], nil
				}
			}
		}
		return nil, notFoundError

	case "recent":
		resp, err := client.ListByGalleryImageComplete(ctx, galleryImageId)
		if err != nil {
			if response.WasNotFound(resp.LatestHttpResponse) {
				return nil, notFoundError
			}
			return nil, fmt.Errorf("retrieving `recent` versions for %s: %+v", galleryImageId, err)
		}
		var image *galleryimageversions.GalleryImageVersion
		var recentDate *time.Time
		// compare dates until we find the image that was updated most recently
		for _, currentImage := range resp.Items {
			if profile := currentImage.Properties.PublishingProfile; profile != nil {
				if profile.PublishedDate != nil {
					publishedDate, err := time.Parse(time.RFC3339, *profile.PublishedDate)
					if err != nil {
						return nil, fmt.Errorf("parsing published date for %s: %+v", galleryImageId, err)
					}
					if recentDate == nil || publishedDate.After(*recentDate) {
						recentDate = pointer.To(publishedDate)
						image = pointer.To(currentImage)
					}
				}
			}
		}

		if image != nil {
			return image, nil
		}

		return nil, notFoundError

	default:
		image, err := client.Get(ctx, id, galleryimageversions.DefaultGetOperationOptions())
		if err != nil {
			if response.WasNotFound(image.HttpResponse) {
				return nil, notFoundError
			}
			return nil, fmt.Errorf("retrieving %s: %+v", id, err)
		}

		if image.Model == nil {
			return nil, fmt.Errorf("model is nil for %s", id)
		}

		return image.Model, nil
	}
}
