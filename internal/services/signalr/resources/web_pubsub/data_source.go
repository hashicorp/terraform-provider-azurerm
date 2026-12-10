// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package web_pubsub

import (
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/webpubsub/2024-03-01/webpubsub"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	signalrclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/signalr/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Azure Web Pubsub service.",
		Read:        dataSourceWebPubsubRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of the Web Pubsub service.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": {
					Description: "The Azure location where the Web Pubsub service exists.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"sku": {
					Type:     pluginsdk.TypeString,
					Computed: true,
				},

				"capacity": {
					Type:     pluginsdk.TypeInt,
					Computed: true,
				},

				"public_port": {
					Description: "The publicly accessible port of the Web Pubsub service which is designed for browser/client use.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"server_port": {
					Description: "The publicly accessible port of the Web Pubsub service which is designed for customer server side use.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"hostname": {
					Description: "The FQDN of the Web Pubsub service.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_access_key": {
					Description: "The primary access key of the Web Pubsub service.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"secondary_access_key": {
					Description: "The secondary access key of the Web Pubsub service.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"primary_connection_string": {
					Description: "The primary connection string of the Web Pubsub service.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"secondary_connection_string": {
					Description: "The secondary connection string of the Web Pubsub service.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"local_auth_enabled": {
					Type:     pluginsdk.TypeBool,
					Computed: true,
				},

				"aad_auth_enabled": {
					Type:     pluginsdk.TypeBool,
					Computed: true,
				},

				"public_network_access_enabled": {
					Type:     pluginsdk.TypeBool,
					Computed: true,
				},

				"tls_client_cert_enabled": {
					Type:     pluginsdk.TypeBool,
					Computed: true,
				},

				"live_trace": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"enabled": {
								Description: "Whether the live trace is enabled.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},

							"connectivity_logs_enabled": {
								Description: "Whether the log category `ConnectivityLogs` is enabled.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},

							"messaging_logs_enabled": {
								Description: "Whether the log category `MessagingLogs` is enabled.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},

							"http_request_logs_enabled": {
								Description: "Whether the log category `HttpRequestLogs` is enabled.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},
						},
					},
				},

				"identity": commonschema.SystemOrUserAssignedIdentityComputed(),

				"external_ip": {
					Type:     pluginsdk.TypeString,
					Computed: true,
				},

				"version": {
					Type:     pluginsdk.TypeString,
					Computed: true,
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceWebPubsubRead(d *pluginsdk.ResourceData, meta any) error {
	client := signalrclient.From(meta).WebPubSubClient.WebPubSub
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := webpubsub.NewWebPubSubID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))
	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %q: %+v", id, err)
	}

	keys, err := client.ListKeys(ctx, id)
	if err != nil {
		return fmt.Errorf("listing keys for %q: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.WebPubSubName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.Normalize(model.Location))

		skuName := ""
		skuCapacity := int64(0)
		if model.Sku != nil {
			skuName = model.Sku.Name
			skuCapacity = *model.Sku.Capacity
		}
		d.Set("sku", skuName)
		d.Set("capacity", skuCapacity)

		if props := model.Properties; props != nil {
			d.Set("external_ip", props.ExternalIP)
			d.Set("hostname", props.HostName)
			d.Set("public_port", props.PublicPort)
			d.Set("server_port", props.ServerPort)
			d.Set("version", props.Version)
			aadAuthEnabled := true
			if props.DisableAadAuth != nil {
				aadAuthEnabled = !(*props.DisableAadAuth)
			}
			d.Set("aad_auth_enabled", aadAuthEnabled)

			disableLocalAuth := false
			if props.DisableLocalAuth != nil {
				disableLocalAuth = !(*props.DisableLocalAuth)
			}
			d.Set("local_auth_enabled", disableLocalAuth)

			publicNetworkAccessEnabled := true
			if props.PublicNetworkAccess != nil {
				publicNetworkAccessEnabled = strings.EqualFold(*props.PublicNetworkAccess, "Enabled")
			}
			d.Set("public_network_access_enabled", publicNetworkAccessEnabled)

			tlsClientCertEnabled := false
			if props.Tls != nil && props.Tls.ClientCertEnabled != nil {
				tlsClientCertEnabled = *props.Tls.ClientCertEnabled
			}
			d.Set("tls_client_cert_enabled", tlsClientCertEnabled)

			if err := d.Set("live_trace", flattenLiveTraceConfig(props.LiveTraceConfiguration)); err != nil {
				return fmt.Errorf("setting `live_trace`: %+v", err)
			}
		}

		identityValue, err := identity.FlattenSystemOrUserAssignedMap(model.Identity)
		if err != nil {
			return fmt.Errorf("flattening `identity`: %+v", err)
		}
		if err := d.Set("identity", identityValue); err != nil {
			return fmt.Errorf("setting `identity`: %+v", err)
		}

		if err := tags.FlattenAndSet(d, model.Tags); err != nil {
			return fmt.Errorf("setting `tags`: %+v", err)
		}
	}

	if model := keys.Model; model != nil {
		d.Set("primary_access_key", model.PrimaryKey)
		d.Set("primary_connection_string", model.PrimaryConnectionString)
		d.Set("secondary_access_key", model.SecondaryKey)
		d.Set("secondary_connection_string", model.SecondaryConnectionString)
	}

	return nil
}
