// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package traffic_manager_geographical_location

import (
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/trafficmanager/2022-04-01/trafficmanagergeographichierarchies"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	trafficmanagerclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/trafficmanager/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access the ID of a specified Traffic Manager Geographical Location within the Geographical Hierarchy.",
		Read:        dataSourceArmTrafficManagerGeographicalLocationRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		Schema: map[string]*pluginsdk.Schema{
			"name": {
				Description:  "The name of the Location, for example `World`, `Europe` or `Germany`.",
				Type:         pluginsdk.TypeString,
				Required:     true,
				ValidateFunc: validation.StringIsNotEmpty,
			},
		},
	}
}

func dataSourceArmTrafficManagerGeographicalLocationRead(d *pluginsdk.ResourceData, meta any) error {
	client := trafficmanagerclient.From(meta).GeographialHierarchiesClient
	ctx, cancel := timeouts.ForRead(account.StopContext(meta), d)
	defer cancel()

	results, err := client.GeographicHierarchiesGetDefault(ctx)
	if err != nil {
		return fmt.Errorf("loading Traffic Manager Geographical Hierarchies: %+v", err)
	}

	name := d.Get("name").(string)

	var result *trafficmanagergeographichierarchies.Region
	if model := results.Model; model != nil {
		if props := model.Properties; props != nil {
			if topLevelRegion := props.GeographicHierarchy; topLevelRegion != nil {
				result = topLevelRegion
				if !geographicalRegionIsMatch(topLevelRegion, name) {
					result = filterGeographicalRegions(topLevelRegion.Regions, name)
				}
			}
		}
	}

	if result == nil || result.Code == nil {
		return fmt.Errorf("couldn't find a Traffic Manager Geographic Location with the name %q", name)
	}

	// NOTE: @tombuildsstuff: this is a unique data source that outputs the location as the ID, so this is fine
	d.SetId(*result.Code) // azignore:AZR001 - unique data source that deliberately uses the location code as its ID
	return nil
}

func filterGeographicalRegions(input *[]trafficmanagergeographichierarchies.Region, name string) *trafficmanagergeographichierarchies.Region {
	if regions := input; regions != nil {
		for _, region := range *regions {
			if geographicalRegionIsMatch(&region, name) {
				return &region
			}

			result := filterGeographicalRegions(region.Regions, name)
			if result != nil {
				return result
			}
		}
	}

	return nil
}

func geographicalRegionIsMatch(input *trafficmanagergeographichierarchies.Region, name string) bool {
	return strings.EqualFold(*input.Name, name)
}
