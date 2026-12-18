// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard_grafana

import (
	"fmt"
	"regexp"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/dashboard/2025-08-01/managedgrafanas"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	dashboardclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/dashboard/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Grafana Dashboard.",
		Read:        dataSourceDashboardGrafanaRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "Name of the grafana dashboard.",
					Type:        pluginsdk.TypeString,
					Required:    true,
					ValidateFunc: validation.StringMatch(
						regexp.MustCompile(`^[a-zA-Z][-a-zA-Z\d]{0,21}[a-zA-Z\d]$`),
						`The name length must be from 2 to 23 characters. The name can only contain letters, numbers and dashes, and it must begin with a letter and end with a letter or digit.`,
					),
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"api_key_enabled": {
					Description: "Whether the API key setting of the Grafana instance is enabled.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"auto_generated_domain_name_label_scope": {
					Description: "Scope for DNS deterministic name hash calculation.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"deterministic_outbound_ip_enabled": {
					Description: "Whether the Grafana instance uses deterministic outbound IPs.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"azure_monitor_workspace_integrations": {
					Description: "Integrations for Azure Monitor Workspace.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"resource_id": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},
						},
					},
				},

				"identity": commonschema.SystemOrUserAssignedIdentityOptionalForceNew(),

				"public_network_access_enabled": {
					Description: "Whether public endpoint access is allowed for this server.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"grafana_major_version": {
					Description: "Major version of Grafana instance.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"grafana_version": {
					Description: "The full Grafana software semantic version deployed.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"outbound_ips": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"endpoint": {
					Description: "The endpoint of the Grafana instance.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"sku": {
					Description: "The name of the SKU used for the Grafana instance.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"zone_redundancy_enabled": {
					Description: "The zone redundancy setting of the Grafana instance.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceDashboardGrafanaRead(d *pluginsdk.ResourceData, meta any) error {
	client := dashboardclient.From(meta).GrafanaResourceClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := managedgrafanas.NewGrafanaID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))
	resp, err := client.GrafanaGet(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.GrafanaName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.Normalize(*model.Location))
		if properties := model.Properties; properties != nil {
			if properties.ApiKey != nil {
				if *properties.ApiKey == managedgrafanas.ApiKeyEnabled {
					d.Set("api_key_enabled", true)
				} else {
					d.Set("api_key_enabled", false)
				}
			}

			if properties.AutoGeneratedDomainNameLabelScope != nil {
				d.Set("auto_generated_domain_name_label_scope", string(*properties.AutoGeneratedDomainNameLabelScope))
			}

			if properties.DeterministicOutboundIP != nil {
				if *properties.DeterministicOutboundIP == managedgrafanas.DeterministicOutboundIPEnabled {
					d.Set("deterministic_outbound_ip_enabled", true)
				} else {
					d.Set("deterministic_outbound_ip_enabled", false)
				}
			}

			if properties.Endpoint != nil {
				d.Set("endpoint", properties.Endpoint)
			}

			if properties.GrafanaIntegrations != nil && properties.GrafanaIntegrations.AzureMonitorWorkspaceIntegrations != nil {
				d.Set("azure_monitor_workspace_integrations", flattenAzureMonitorWorkspaceIntegrations(*properties.GrafanaIntegrations.AzureMonitorWorkspaceIntegrations))
			}

			if properties.GrafanaVersion != nil {
				d.Set("grafana_version", properties.GrafanaVersion)
			}

			if properties.GrafanaMajorVersion != nil {
				d.Set("grafana_major_version", properties.GrafanaMajorVersion)
			}

			if properties.OutboundIPs != nil {
				d.Set("outbound_ips", properties.OutboundIPs)
			}

			if properties.PublicNetworkAccess != nil {
				if *properties.PublicNetworkAccess == managedgrafanas.PublicNetworkAccessEnabled {
					d.Set("public_network_access_enabled", true)
				} else {
					d.Set("public_network_access_enabled", false)
				}
			}

			if properties.ZoneRedundancy != nil {
				if *properties.ZoneRedundancy == managedgrafanas.ZoneRedundancyEnabled {
					d.Set("zone_redundancy_enabled", true)
				} else {
					d.Set("zone_redundancy_enabled", false)
				}
			}
		}

		if model.Sku != nil {
			d.Set("sku", model.Sku.Name)
		}

		flattenedIdentity, err := identity.FlattenSystemAndUserAssignedMap((*identity.SystemAndUserAssignedMap)(model.Identity))
		if err != nil {
			return fmt.Errorf("flattening `identity`: %+v", err)
		}

		if err := d.Set("identity", flattenedIdentity); err != nil {
			return fmt.Errorf("setting `identity`: %+v", err)
		}

		if err := tags.FlattenAndSet(d, model.Tags); err != nil {
			return err
		}
	}

	return nil
}

func flattenAzureMonitorWorkspaceIntegrations(integrations []managedgrafanas.AzureMonitorWorkspaceIntegration) []any {
	result := make([]any, len(integrations))
	for i, integration := range integrations {
		result[i] = map[string]any{
			"resource_id": integration.AzureMonitorWorkspaceResourceId,
		}
	}
	return result
}
