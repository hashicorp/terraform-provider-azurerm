// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package platform_image

import (
	"errors"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2024-03-01/virtualmachineimages"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	computeclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/compute/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about a Platform Image.",
		Read:        dataSourcePlatformImageRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"location": commonschema.Location(),

				"publisher": {
					Description: "The Publisher associated with the Platform Image.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"offer": {
					Description: "The Offer associated with the Platform Image.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"sku": {
					Description: "The SKU of the Platform Image.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"version": {
					Description: "The version of the Platform Image.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					// Note: O+C because Azure assigns a version when not explicitly set
					Computed: true,
				},
			}
		}),
	}
}

func dataSourcePlatformImageRead(d *pluginsdk.ResourceData, meta any) error {
	client := computeclient.From(meta).VirtualMachineImagesClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := virtualmachineimages.NewSkuID(subscriptionId, location.Normalize(d.Get("location").(string)), d.Get("publisher").(string), d.Get("offer").(string), d.Get("sku").(string))

	result, err := client.List(ctx, id, virtualmachineimages.DefaultListOperationOptions())
	if err != nil {
		return fmt.Errorf("retrieving: %+v", err)
	}

	if result.Model == nil {
		return errors.New("retrieving: `model` was nil")
	}

	var image *virtualmachineimages.VirtualMachineImageResource
	if v, ok := d.GetOk("version"); ok {
		version := v.(string)
		for _, item := range *result.Model {
			if item.Name == version {
				image = &item
				break
			}
		}
		if image == nil {
			return fmt.Errorf("could not find image for %s", id)
		}
	} else {
		// get the latest image (the last value is the latest, apparently)
		// list can be empty if user hasn't licensed any matching images
		if len(*result.Model) == 0 {
			return fmt.Errorf("no images available to this user for %s", id)
		}
		image = &(*result.Model)[len(*result.Model)-1]
	}

	imageId, err := virtualmachineimages.ParseSkuVersionIDInsensitively(*image.Id)
	if err != nil {
		return err
	}
	d.SetId(imageId.ID())

	d.Set("location", location.Normalize(image.Location))
	d.Set("publisher", id.PublisherName)
	d.Set("offer", id.OfferName)
	d.Set("sku", id.SkuName)
	d.Set("version", image.Name)

	return nil
}
