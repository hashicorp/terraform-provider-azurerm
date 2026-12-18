// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package maintenance_configuration

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/maintenance/2023-04-01/maintenanceconfigurations"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	maintenanceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/maintenance/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Maintenance Configuration.",
		Read:        dataSourceArmMaintenanceConfigurationRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Maintenance Configuration.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"scope": {
					Description: "The scope of the Maintenance Configuration.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"visibility": {
					Description: "The visibility of the Maintenance Configuration.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"window": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"start_date_time": {
								Description: "Effective start date of the maintenance window.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"expiration_date_time": {
								Description: "Effective expiration date of the maintenance window.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"duration": {
								Description: "The duration of the maintenance window.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"time_zone": {
								Description: "The time zone for the maintenance window.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"recur_every": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},
						},
					},
				},

				"properties": {
					Description: "The properties assigned to the resource.",
					Type:        pluginsdk.TypeMap,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"install_patches": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"linux": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"classifications_to_include": {
											Description: "List of classification categories of patches to be patched.",
											Type:        pluginsdk.TypeList,
											Computed:    true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeString,
											},
										},
										"package_names_mask_to_exclude": {
											Description: "List of package names to be excluded from patching.",
											Type:        pluginsdk.TypeList,
											Computed:    true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeString,
											},
										},
										"package_names_mask_to_include": {
											Description: "List of package names to be included for patching.",
											Type:        pluginsdk.TypeList,
											Computed:    true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeString,
											},
										},
									},
								},
							},
							"windows": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"classifications_to_include": {
											Description: "List of classification categories of patches to be patched.",
											Type:        pluginsdk.TypeList,
											Computed:    true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeString,
											},
										},
										"kb_numbers_to_exclude": {
											Type:     pluginsdk.TypeList,
											Computed: true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeString,
											},
										},
										"kb_numbers_to_include": {
											Type:     pluginsdk.TypeList,
											Computed: true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeString,
											},
										},
									},
								},
							},
							"reboot": {
								Description: "Possible reboot preference as defined by the user based on which it would be decided to reboot the machine or not after the patch operation is completed.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"in_guest_user_patch_mode": {
					Description: "The in guest user patch mode.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceArmMaintenanceConfigurationRead(d *pluginsdk.ResourceData, meta any) error {
	client := maintenanceclient.From(meta).ConfigurationsClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := maintenanceconfigurations.NewMaintenanceConfigurationID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))
	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())
	d.Set("name", id.MaintenanceConfigurationName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		if props := model.Properties; props != nil {
			d.Set("scope", pointer.FromEnum(props.MaintenanceScope))
			d.Set("visibility", pointer.FromEnum(props.Visibility))

			properties := flattenExtensionProperties(props.ExtensionProperties)
			if properties["InGuestPatchMode"] != nil {
				d.Set("in_guest_user_patch_mode", properties["InGuestPatchMode"])
				delete(properties, "InGuestPatchMode")
			}
			d.Set("properties", properties)

			if err := d.Set("window", flattenMaintenanceConfigurationWindow(props.MaintenanceWindow)); err != nil {
				return fmt.Errorf("setting `window`: %+v", err)
			}

			if err := d.Set("install_patches", flattenMaintenanceConfigurationInstallPatches(props.InstallPatches)); err != nil {
				return fmt.Errorf("setting `install_patches`: %+v", err)
			}
		}
		d.Set("location", location.NormalizeNilable(model.Location))
		if err = tags.FlattenAndSet(d, model.Tags); err != nil {
			return err
		}
	}
	return nil
}
