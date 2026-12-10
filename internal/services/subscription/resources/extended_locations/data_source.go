// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package extended_locations

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/resources/2022-12-01/subscriptions"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	subscriptionclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/subscription/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "This data source returns the available Extended Locations for a specific Azure Region.",
		Read:        dataSourceExtendedLocationsRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"location": commonschema.LocationWithoutForceNew(),

				"extended_locations": {
					Description: "The available extended locations for the Azure Location.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},
			}
		}),
	}
}

func dataSourceExtendedLocationsRead(d *pluginsdk.ResourceData, meta any) error {
	client := subscriptionclient.From(meta).SubscriptionsClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := commonids.NewSubscriptionID(subscriptionId)
	opts := subscriptions.DefaultListLocationsOperationOptions()
	opts.IncludeExtendedLocations = pointer.To(true)
	resp, err := client.ListLocations(ctx, id, opts)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}
	if resp.Model == nil {
		return fmt.Errorf("retrieving %s: `model` was nil", id)
	}

	normalizedLocation := location.Normalize(d.Get("location").(string))
	d.SetId(fmt.Sprintf("%s/locations/%s", id.ID(), normalizedLocation))

	extendedLocations := getExtendedLocations(resp.Model, normalizedLocation)
	if len(extendedLocations) == 0 {
		return fmt.Errorf("no extended locations were found for the location %q", normalizedLocation)
	}
	if err := d.Set("extended_locations", extendedLocations); err != nil {
		return fmt.Errorf("setting `extended_locations`: %+v", err)
	}

	return nil
}

func getExtendedLocations(input *[]subscriptions.Location, normalizedLocation string) []any {
	results := make([]any, 0)
	if input == nil {
		return results
	}

	for _, item := range *input {
		if item.Type == nil || item.Metadata == nil || item.Metadata.HomeLocation == nil || item.Name == nil {
			continue
		}

		if *item.Type != subscriptions.LocationTypeEdgeZone {
			continue
		}

		if location.Normalize(*item.Metadata.HomeLocation) != normalizedLocation {
			continue
		}

		results = append(results, location.Normalize(*item.Name))
	}

	return results
}
