// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package location

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/resources/2022-12-01/subscriptions"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	subscriptionclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/subscription/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

var _ sdk.DataSource = DataSource{}

type DataSource struct{}

type LocationDataSourceModel struct {
	Location     string                `tfschema:"location"`
	DisplayName  string                `tfschema:"display_name"`
	ZoneMappings []LocationZoneMapping `tfschema:"zone_mappings"`
}

type LocationZoneMapping struct {
	LogicalZone  string `tfschema:"logical_zone"`
	PhysicalZone string `tfschema:"physical_zone"`
}

func (r DataSource) ResourceType() string {
	return "azurerm_location"
}

func (r DataSource) Description() string {
	return "Use this data source to access information of a specific physical location."
}

func (r DataSource) ModelObject() any {
	return &LocationDataSourceModel{}
}

func (r DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"location": commonschema.LocationWithoutForceNew(),
	}
}

func (r DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"display_name": {
			Description: "The display name of the location.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
		"zone_mappings": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"logical_zone": {
						Description: "The logical zone ID for the Availability Zone.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
					"physical_zone": {
						Description: "The fully qualified physical zone ID of Availability Zone to which logical zone ID is mapped to.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},
	}
}

func (r DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := subscriptionclient.From(metadata.Client).SubscriptionsClient
			subscriptionId := account.From(metadata.Client).SubscriptionId

			id := commonids.NewSubscriptionID(subscriptionId)
			resp, err := client.ListLocations(ctx, id, subscriptions.DefaultListLocationsOperationOptions())
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return fmt.Errorf("%s was not found", id)
				}

				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			if resp.Model == nil {
				return fmt.Errorf("retrieving %s: model was nil", id)
			}

			if resp.Model == nil {
				return fmt.Errorf("retrieving %s: model value was nil", id)
			}

			var model LocationDataSourceModel
			if err := metadata.Decode(&model); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			normalizedLocation := location.Normalize(model.Location)

			locationValue, err := getLocation(normalizedLocation, resp.Model)
			if err != nil {
				return err
			}

			var state LocationDataSourceModel
			state.ZoneMappings = flattenZonesMapping(locationValue)
			state.DisplayName = pointer.From(locationValue.DisplayName)
			state.Location = normalizedLocation

			metadata.ResourceData.SetId(fmt.Sprintf("%s/locations/%s", id.ID(), normalizedLocation))

			return metadata.Encode(&state)
		},
	}
}

func getLocation(location string, input *[]subscriptions.Location) (*subscriptions.Location, error) {
	for _, item := range *input {
		if pointer.From(item.Name) == location && strings.EqualFold(pointer.FromEnum(item.Metadata.RegionType), "Physical") {
			return &item, nil
		}
	}

	return nil, fmt.Errorf("no location was found for `%s`", location)
}

func flattenZonesMapping(location *subscriptions.Location) (zoneMappings []LocationZoneMapping) {
	zoneMappings = make([]LocationZoneMapping, 0)

	if location == nil || location.AvailabilityZoneMappings == nil {
		return zoneMappings
	}

	for _, zoneMapping := range *location.AvailabilityZoneMappings {
		locationZoneMapping := LocationZoneMapping{
			LogicalZone:  pointer.From(zoneMapping.LogicalZone),
			PhysicalZone: pointer.From(zoneMapping.PhysicalZone),
		}

		zoneMappings = append(zoneMappings, locationZoneMapping)
	}

	return zoneMappings
}
