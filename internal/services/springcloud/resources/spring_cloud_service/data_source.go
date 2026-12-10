// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package spring_cloud_service

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	springcloudclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/springcloud/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/springcloud/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tags"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description:        "Use this data source to access information about an existing Spring Cloud Service.",
		DeprecationMessage: "Azure Spring Apps is now deprecated and will be retired on 2028-05-31 - as such the `azurerm_spring_cloud_service` data source is deprecated and will be removed in a future major version of the AzureRM Provider. See https://aka.ms/asaretirement for more information.",

		Read: dataSourceSpringCloudServiceRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Spring Cloud Service resource.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.SpringCloudServiceName,
				},

				"location": commonschema.LocationComputed(),

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"config_server_git_setting": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"uri": {
								Description: "The URI of the Git repository.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"label": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},

							"search_paths": {
								Description: "An array of strings used to search subdirectories of the Git repository.",
								Type:        pluginsdk.TypeList,
								Computed:    true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
								},
							},

							"http_basic_auth": DataSourceSchemaConfigServerHttpBasicAuth(),

							"ssh_auth": DataSourceSchemaConfigServerSSHAuth(),

							"repository": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"name": {
											Description: "The name to identify on the Git repository.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
										"uri": {
											Description: "The URI of the Git repository.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
										"label": {
											Type:     pluginsdk.TypeString,
											Computed: true,
										},
										"pattern": {
											Description: "An array of strings used to match an application name. For each pattern, use the `{application}/{profile}` format with wildcards.",
											Type:        pluginsdk.TypeList,
											Computed:    true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeString,
											},
										},
										"search_paths": {
											Description: "An array of strings used to search subdirectories of the Git repository.",
											Type:        pluginsdk.TypeList,
											Computed:    true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeString,
											},
										},

										"http_basic_auth": DataSourceSchemaConfigServerHttpBasicAuth(),

										"ssh_auth": DataSourceSchemaConfigServerSSHAuth(),
									},
								},
							},
						},
					},
				},

				"outbound_public_ip_addresses": {
					Description: "A list of the outbound Public IP Addresses used by this Spring Cloud Service.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"required_network_traffic_rules": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"protocol": {
								Description: "The protocol of required traffic.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"port": {
								Description: "The port of required traffic.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},

							"ip_addresses": {
								Description: "The IP list of required traffic.",
								Type:        pluginsdk.TypeList,
								Computed:    true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
								},
							},

							"fqdns": {
								Description: "The FQDN list of required traffic.",
								Type:        pluginsdk.TypeList,
								Computed:    true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
								},
							},

							"direction": {
								Description: "The direction of required traffic.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceSpringCloudServiceRead(d *pluginsdk.ResourceData, meta any) error {
	client := springcloudclient.From(meta).ServicesClient
	configServersClient := springcloudclient.From(meta).ConfigServersClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := commonids.NewSpringCloudServiceID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id.ResourceGroupName, id.ServiceName)
	if err != nil {
		if response.WasNotFound(resp.Response.Response) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.ServiceName)
	d.Set("resource_group_name", id.ResourceGroupName)
	d.Set("location", location.NormalizeNilable(resp.Location))

	if resp.Sku != nil && resp.Sku.Name != nil && *resp.Sku.Name != "E0" {
		configServer, err := configServersClient.Get(ctx, id.ResourceGroupName, id.ServiceName)
		if err != nil {
			return fmt.Errorf("retrieving config server configuration for %s: %+v", id, err)
		}
		if err := d.Set("config_server_git_setting", flattenSpringCloudConfigServerGitProperty(configServer.Properties, d)); err != nil {
			return fmt.Errorf("setting `config_server_git_setting`: %+v", err)
		}
	}

	if props := resp.Properties; props != nil {
		if err := d.Set("outbound_public_ip_addresses", flattenOutboundPublicIPAddresses(props.NetworkProfile)); err != nil {
			return fmt.Errorf("setting `outbound_public_ip_addresses`: %+v", err)
		}

		if err := d.Set("required_network_traffic_rules", flattenRequiredTraffic(props.NetworkProfile)); err != nil {
			return fmt.Errorf("setting `required_network_traffic_rules`: %+v", err)
		}
	}

	return tags.FlattenAndSet(d, resp.Tags)
}
