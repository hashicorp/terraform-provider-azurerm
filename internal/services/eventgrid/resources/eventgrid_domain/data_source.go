// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package eventgrid_domain

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/eventgrid/2025-02-15/domains"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	eventgridclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/eventgrid/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing EventGrid Domain.",
		Read:        dataSourceEventGridDomainRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the EventGrid Domain resource.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"location": commonschema.LocationComputed(),

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"input_schema": {
					Description: "The schema in which incoming events will be published to this domain.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				// lintignore:XS003
				"input_mapping_fields": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"id": {
								Description: "The ID of the EventGrid Event associated with the domain.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"topic": {
								Description: "The topic of the EventGrid Event associated with the domain.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"event_time": {
								Description: "The event time of the EventGrid Event associated with the domain.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"event_type": {
								Description: "The event type of the EventGrid Event associated with the domain.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"subject": {
								Description: "The subject of the EventGrid Event associated with the domain.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"data_version": {
								Description: "The data version of the EventGrid Event associated with the domain.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				// lintignore:XS003
				"input_mapping_default_values": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"event_type": {
								Description: "The default event type of the EventGrid Event associated with the domain.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"subject": {
								Description: "The default subject of the EventGrid Event associated with the domain.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"data_version": {
								Description: "The default data version of the EventGrid Event associated with the domain.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"public_network_access_enabled": {
					Description: "Whether public network access is allowed for this server.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"inbound_ip_rule": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"ip_mask": {
								Description: "The IP mask (CIDR) to match on.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"action": {
								Description: "The action to take when the rule is matched.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"endpoint": {
					Description: "The Endpoint associated with the EventGrid Domain.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"primary_access_key": {
					Description: "The primary access key associated with the EventGrid Domain.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"secondary_access_key": {
					Description: "The secondary access key associated with the EventGrid Domain.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"tags": commonschema.TagsDataSource(),

				"identity": commonschema.SystemOrUserAssignedIdentityComputed(),
			}
		}),
	}
}

func dataSourceEventGridDomainRead(d *pluginsdk.ResourceData, meta any) error {
	client := eventgridclient.From(meta).Domains
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := domains.NewDomainID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	keys, err := client.ListSharedAccessKeys(ctx, id)
	if err != nil {
		if !response.WasForbidden(resp.HttpResponse) {
			return fmt.Errorf("retrieving Shared Access Keys for %s: %+v", id, err)
		}
	}

	d.SetId(id.ID())

	d.Set("name", id.DomainName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.Normalize(model.Location))

		if props := model.Properties; props != nil {
			d.Set("endpoint", props.Endpoint)

			inputSchema := ""
			if props.InputSchema != nil {
				inputSchema = string(*props.InputSchema)
			}
			d.Set("input_schema", inputSchema)

			if err := d.Set("input_mapping_fields", flattenDomainInputMapping(props.InputSchemaMapping)); err != nil {
				return fmt.Errorf("setting `input_schema_mapping_fields` for %s: %+v", id, err)
			}

			if err := d.Set("input_mapping_default_values", flattenDomainInputMappingDefaultValues(props.InputSchemaMapping)); err != nil {
				return fmt.Errorf("setting `input_schema_mapping_fields` for %s: %+v", id, err)
			}

			publicNetworkAccessEnabled := true
			if props.PublicNetworkAccess != nil && *props.PublicNetworkAccess == domains.PublicNetworkAccessDisabled {
				publicNetworkAccessEnabled = false
			}
			d.Set("public_network_access_enabled", publicNetworkAccessEnabled)

			if err := d.Set("inbound_ip_rule", flattenDomainInboundIPRules(props.InboundIPRules)); err != nil {
				return fmt.Errorf("setting `inbound_ip_rule` in %s: %+v", id, err)
			}

			flattenedIdentity, err := identity.FlattenSystemAndUserAssignedMap(model.Identity)
			if err != nil {
				return fmt.Errorf("flattening `identity`: %+v", err)
			}
			if err := d.Set("identity", flattenedIdentity); err != nil {
				return fmt.Errorf("setting `identity`: %+v", err)
			}
		}

		if err := tags.FlattenAndSet(d, model.Tags); err != nil {
			return fmt.Errorf("setting `tags`: %+v", err)
		}
	}

	if model := keys.Model; model != nil {
		d.Set("primary_access_key", model.Key1)
		d.Set("secondary_access_key", model.Key2)
	}

	return nil
}
