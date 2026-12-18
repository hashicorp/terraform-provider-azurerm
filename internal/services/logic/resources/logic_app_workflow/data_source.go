// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package logic_app_workflow

import (
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/logic/2019-05-01/workflows"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	logicclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/logic/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Logic App Workflow.",
		Read:        dataSourceLogicAppWorkflowRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of the Logic App Workflow.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"logic_app_integration_account_id": {
					Description: "The ID of the integration account linked by this Logic App Workflow.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				// TODO: should Parameters be split out into their own object to allow validation on the different sub-types?
				"parameters": {
					Description: "A map of Key-Value pairs.",
					Type:        pluginsdk.TypeMap,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"workflow_schema": {
					Description: "The Schema used for this Logic App Workflow.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"workflow_version": {
					Description: "The version of the Schema used for this Logic App Workflow.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"identity": commonschema.SystemOrUserAssignedIdentityComputed(),

				"access_endpoint": {
					Description: "The Access Endpoint for the Logic App Workflow.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"connector_endpoint_ip_addresses": {
					Description: "The list of access endpoint IP addresses of connector.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
				},
				"connector_outbound_ip_addresses": {
					Description: "The list of outgoing IP addresses of connector.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
				},
				"workflow_endpoint_ip_addresses": {
					Description: "The list of access endpoint IP addresses of workflow.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
				},
				"workflow_outbound_ip_addresses": {
					Description: "The list of outgoing IP addresses of workflow.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceLogicAppWorkflowRead(d *pluginsdk.ResourceData, meta any) error {
	client := logicclient.From(meta).WorkflowClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := workflows.NewWorkflowID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("the Logic App Workflow %s was not found", id)
		}

		return fmt.Errorf("making Read request on Logic App Workflow %s: %+v", id, err)
	}

	d.SetId(id.ID())

	if model := resp.Model; model != nil {
		d.Set("location", location.NormalizeNilable(model.Location))

		identity, err := identity.FlattenSystemOrUserAssignedMap(model.Identity)
		if err != nil {
			return err
		}
		d.Set("identity", identity)

		if props := model.Properties; props != nil {
			if err := d.Set("parameters", flattenLogicAppDataSourceWorkflowParameters(props.Parameters)); err != nil {
				return fmt.Errorf("setting `parameters`: %+v", err)
			}

			d.Set("access_endpoint", props.AccessEndpoint)

			if props.EndpointsConfiguration == nil || props.EndpointsConfiguration.Connector == nil {
				d.Set("connector_endpoint_ip_addresses", []any{})
				d.Set("connector_outbound_ip_addresses", []any{})
			} else {
				d.Set("connector_endpoint_ip_addresses", flattenIPAddresses(props.EndpointsConfiguration.Connector.AccessEndpointIPAddresses))
				d.Set("connector_outbound_ip_addresses", flattenIPAddresses(props.EndpointsConfiguration.Connector.OutgoingIPAddresses))
			}

			if props.EndpointsConfiguration == nil || props.EndpointsConfiguration.Workflow == nil {
				d.Set("workflow_endpoint_ip_addresses", []any{})
				d.Set("workflow_outbound_ip_addresses", []any{})
			} else {
				d.Set("workflow_endpoint_ip_addresses", flattenIPAddresses(props.EndpointsConfiguration.Workflow.AccessEndpointIPAddresses))
				d.Set("workflow_outbound_ip_addresses", flattenIPAddresses(props.EndpointsConfiguration.Workflow.OutgoingIPAddresses))
			}

			if definition := props.Definition; definition != nil {
				definitionRaw := *props.Definition
				if v, ok := definitionRaw.(map[string]any); ok {
					d.Set("workflow_schema", v["$schema"].(string))
					d.Set("workflow_version", v["contentVersion"].(string))
				}
			}

			if props.IntegrationAccount != nil && props.IntegrationAccount.Id != nil {
				d.Set("logic_app_integration_account_id", props.IntegrationAccount.Id)
			}
		}

		return tags.FlattenAndSet(d, model.Tags)
	}

	return nil
}

func flattenLogicAppDataSourceWorkflowParameters(input *map[string]workflows.WorkflowParameter) map[string]any {
	output := make(map[string]any)
	if input == nil {
		return output
	}

	for k, v := range *input {
		// we only support string parameters at this time
		if v.Value != nil {
			rawValue := *v.Value
			val, ok := rawValue.(string)
			if !ok {
				log.Printf("[DEBUG] Skipping parameter %q since it's not a string", k)
			}

			output[k] = val
		}
	}

	return output
}
