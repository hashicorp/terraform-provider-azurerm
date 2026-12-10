// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package private_link_service_endpoint_connections

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/privateendpoints"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/privatelinkservices"
	networkclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access endpoint connection information about an existing Private Link Service.",
		Read:        dataSourcePrivateLinkServiceEndpointConnectionsRead,
		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"service_id": {
					Description:  "The resource ID of the Private Link Service.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: privatelinkservices.ValidatePrivateLinkServiceID,
				},

				"service_name": {
					Description: "The name of the Private Link Service.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"location": commonschema.LocationComputed(),

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"private_endpoint_connections": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"connection_id": {
								Description: "The resource ID of the Private Link Service connection between the Private Link Service and the Private Link endpoint.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"connection_name": {
								Description: "The name of the connection between the Private Link Service and the Private Link endpoint.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"private_endpoint_id": {
								Description: "The resource ID of the Private Link endpoint.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"private_endpoint_name": {
								Description: "The name of the Private Link endpoint.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"action_required": {
								Description: "A message indicating if changes on the service provider require any updates.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"description": {
								Description: "The request for approval message or the reason for rejection message.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"status": {
								Description: "The state of the connection between the Private Link Service and the Private Link endpoint.",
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

func dataSourcePrivateLinkServiceEndpointConnectionsRead(d *pluginsdk.ResourceData, meta any) error {
	client := networkclient.From(meta).PrivateLinkServices
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	serviceId := d.Get("service_id").(string)

	id, err := privatelinkservices.ParsePrivateLinkServiceID(serviceId)
	if err != nil {
		return err
	}

	resp, err := client.Get(ctx, *id, privatelinkservices.DefaultGetOperationOptions())
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.Set("service_id", id.ID())
	d.Set("service_name", id.PrivateLinkServiceName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.NormalizeNilable(model.Location))

		if props := model.Properties; props != nil {
			if err := d.Set("private_endpoint_connections", dataSourceflattenPrivateLinkServicePrivateEndpointConnections(props.PrivateEndpointConnections)); err != nil {
				return fmt.Errorf("setting `private_endpoint_connections`: %+v", err)
			}
		}
	}

	privateEndpointId := privatelinkservices.NewPrivateEndpointConnectionID(id.SubscriptionId, id.ResourceGroupName, id.PrivateLinkServiceName, id.PrivateLinkServiceName)

	d.SetId(privateEndpointId.ID())

	return nil
}

func dataSourceflattenPrivateLinkServicePrivateEndpointConnections(input *[]privatelinkservices.PrivateEndpointConnection) []any {
	results := make([]any, 0)
	if input == nil {
		return results
	}

	for _, item := range *input {
		v := make(map[string]any)
		if id := item.Id; id != nil {
			v["connection_id"] = *id
		}
		if name := item.Name; name != nil {
			v["connection_name"] = *name
		}

		if props := item.Properties; props != nil {
			if p := props.PrivateEndpoint; p != nil {
				if id := p.Id; id != nil {
					v["private_endpoint_id"] = *id

					id, _ := privateendpoints.ParsePrivateEndpointID(*id)
					if id.PrivateEndpointName != "" {
						v["private_endpoint_name"] = id.PrivateEndpointName
					}
				}
			}

			if s := props.PrivateLinkServiceConnectionState; s != nil {
				if a := s.ActionsRequired; a != nil {
					v["action_required"] = *a
				} else {
					v["action_required"] = "none"
				}
				if d := s.Description; d != nil {
					v["description"] = *d
				}
				if t := s.Status; t != nil {
					v["status"] = *t
				}
			}
		}

		results = append(results, v)
	}

	return results
}
