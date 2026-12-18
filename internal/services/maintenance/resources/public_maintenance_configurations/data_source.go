// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package public_maintenance_configurations

import (
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/maintenance/2023-04-01/publicmaintenanceconfigurations"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	maintenanceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/maintenance/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

const (
	recurMondayToThursday = "Monday-Thursday"
	recurFridayToSunday   = "Friday-Sunday"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about existing Public Maintenance Configurations.",
		Read:        dataSourcePublicMaintenanceConfigurationsRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"location": {
					Description: "The Azure location to filter the list of Public Maintenance Configurations against.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					StateFunc:   location.StateFunc,
				},

				"scope": {
					Description: "The scope to filter the list of Public Maintenance Configurations against.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					ValidateFunc: validation.StringInSlice([]string{
						string(publicmaintenanceconfigurations.MaintenanceScopeExtension),
						string(publicmaintenanceconfigurations.MaintenanceScopeHost),
						string(publicmaintenanceconfigurations.MaintenanceScopeInGuestPatch),
						string(publicmaintenanceconfigurations.MaintenanceScopeOSImage),
						string(publicmaintenanceconfigurations.MaintenanceScopeSQLDB),
						string(publicmaintenanceconfigurations.MaintenanceScopeSQLManagedInstance),
					}, false),
				},

				"recur_every": {
					Description: "The recurring window to filter the list of Public Maintenance Configurations against.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					ValidateFunc: validation.StringInSlice([]string{
						recurMondayToThursday,
						recurFridayToSunday,
					}, false),
				},

				"configs": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The name of the Public Maintenance Configuration.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"id": {
								Description: "The ID of the Public Maintenance Configuration.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"location": {
								Description: "The Azure location of the Public Maintenance Configuration.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"description": {
								Description: "A description of the Public Maintenance Configuration.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"duration": {
								Description: "The duration of the Public Maintenance Configuration window.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"maintenance_scope": {
								Description: "The scope of the Public Maintenance Configuration.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"time_zone": {
								Description: "The time zone for the maintenance window.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"recur_every": {
								Description: "The rate at which a maintenance window is expected to recur.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},
			}
		}),
	}
}

func dataSourcePublicMaintenanceConfigurationsRead(d *pluginsdk.ResourceData, meta any) error {
	client := maintenanceclient.From(meta).PublicConfigurationsClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	subId := commonids.NewSubscriptionID(subscriptionId)
	resp, err := client.List(ctx, subId)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return errors.New("no Public Maintenance Configurations were found")
		}
		return fmt.Errorf("retrieving Public Maintenance Configurations: %+v", err)
	}

	filteredPublicConfigs := make([]any, 0)

	recurEveryFilterRaw := d.Get("recur_every").(string)
	recurEveryFilter := recurEveryFilterRaw
	switch recurEveryFilterRaw {
	case recurFridayToSunday:
		recurEveryFilter = "week Friday, Saturday, Sunday"
	case recurMondayToThursday:
		recurEveryFilter = "week Monday, Tuesday, Wednesday, Thursday"
	}

	locationFilter := location.Normalize(d.Get("location").(string))
	scopeFilter := d.Get("scope").(string)

	if resp.Model != nil {
		if resp.Model.Value != nil {
			for _, maintenanceConfig := range *resp.Model.Value {
				var configLocation, configRecurEvery, configScope string
				if maintenanceConfig.Location != nil {
					configLocation = location.Normalize(*maintenanceConfig.Location)
				}
				if props := maintenanceConfig.Properties; props != nil {
					if props.MaintenanceWindow != nil && props.MaintenanceWindow.RecurEvery != nil {
						configRecurEvery = *props.MaintenanceWindow.RecurEvery
					}

					if props.MaintenanceScope != nil {
						configScope = string(*props.MaintenanceScope)
					}
				}

				if locationFilter != "" && locationFilter != configLocation {
					continue
				}
				if recurEveryFilter != "" && recurEveryFilter != configRecurEvery {
					continue
				}
				if scopeFilter != "" && scopeFilter != configScope {
					continue
				}

				filteredPublicConfigs = append(filteredPublicConfigs, flattenPublicMaintenanceConfiguration(maintenanceConfig))
			}
		}
	}
	if len(filteredPublicConfigs) == 0 {
		return errors.New("no Public Maintenance Configurations were found")
	}

	if err := d.Set("configs", filteredPublicConfigs); err != nil {
		return fmt.Errorf("setting `configs`: %+v", err)
	}

	id := fmt.Sprintf("publicMaintenanceConfigurations/location=%s;scope=%s;recurEvery=%s", locationFilter, scopeFilter, recurEveryFilterRaw)
	d.SetId(base64.StdEncoding.EncodeToString([]byte(id)))
	return nil
}

func flattenPublicMaintenanceConfiguration(config publicmaintenanceconfigurations.MaintenanceConfiguration) map[string]any {
	output := make(map[string]any)

	output["name"] = ""
	if config.Name != nil {
		output["name"] = *config.Name
	}

	output["id"] = ""
	if config.Id != nil {
		output["id"] = *config.Id
	}

	output["location"] = ""
	if config.Location != nil {
		output["location"] = location.Normalize(*config.Location)
	}

	var description, recurEvery, timeZone, duration, scope string
	if props := config.Properties; props != nil {
		if props.ExtensionProperties != nil {
			extensionProperties := *props.ExtensionProperties
			if configDescription, ok := extensionProperties["description"]; ok {
				description = configDescription
			}
		}

		if config.Properties.MaintenanceScope != nil {
			scope = string(*config.Properties.MaintenanceScope)
		}

		if props.MaintenanceWindow != nil {
			if props.MaintenanceWindow.RecurEvery != nil {
				recurEvery = *props.MaintenanceWindow.RecurEvery
			}
			if props.MaintenanceWindow.TimeZone != nil {
				timeZone = *props.MaintenanceWindow.TimeZone
			}
			if props.MaintenanceWindow.Duration != nil {
				duration = *props.MaintenanceWindow.Duration
			}
		}
	}

	output["description"] = description
	output["recur_every"] = recurEvery
	output["time_zone"] = timeZone
	output["duration"] = duration
	output["maintenance_scope"] = scope

	return output
}
