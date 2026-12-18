// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package databricks_workspace_private_endpoint_connection

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/databricks/2026-01-01/workspaces"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/privateendpoints"
	databricksclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/databricks/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information on an existing Databricks Workspace Private Endpoint connection state.",
		Read:        dataSourceDatabricksWorkspacePrivateEndpointConnectionRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"workspace_id": {
					Description:  "The resource ID of the Databricks Workspace.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: workspaces.ValidateWorkspaceID,
				},

				"private_endpoint_id": {
					Description:  "The resource ID of the Private Endpoint.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: privateendpoints.ValidatePrivateEndpointID,
				},

				"connections": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"workspace_private_endpoint_id": {
								Description: "The Databricks Workspace resource ID for the Private Link endpoint.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"name": {
								Description: "The name of the Private Endpoint connection.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"status": {
								Description: "The status of a Private Endpoint connection.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"description": {
								Description: "The description for the current state of a Private Endpoint connection.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"action_required": {
								Description: "Actions required for a Private Endpoint connection.",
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

func dataSourceDatabricksWorkspacePrivateEndpointConnectionRead(d *pluginsdk.ResourceData, meta any) error {
	client := databricksclient.From(meta).WorkspacesClient
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()
	workspace := d.Get("workspace_id").(string)

	id, err := workspaces.ParseWorkspaceID(workspace)
	if err != nil {
		return err
	}

	resp, err := client.Get(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", *id)
		}

		return fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	d.SetId(id.ID())

	d.Set("workspace_id", workspace)
	d.Set("private_endpoint_id", d.Get("private_endpoint_id").(string))

	if model := resp.Model; model != nil {
		if err := d.Set("connections", flattenPrivateEndpointConnections(model.Properties.PrivateEndpointConnections)); err != nil {
			return fmt.Errorf("setting `connections`: %+v", err)
		}
	}

	return nil
}

func flattenPrivateEndpointConnections(input *[]workspaces.PrivateEndpointConnection) []any {
	results := make([]any, 0)
	if input == nil {
		return results
	}

	for _, v := range *input {
		name := pointer.From(v.Name)

		workspacePrivateEndpointId := pointer.From(v.Id)

		connState := v.Properties.PrivateLinkServiceConnectionState
		actionRequired := pointer.From(connState.ActionsRequired)
		description := pointer.From(connState.Description)
		status := ""
		if connState.Status != "" {
			status = string(connState.Status)
		}

		results = append(results, map[string]any{
			"action_required":               actionRequired,
			"description":                   description,
			"name":                          name,
			"status":                        status,
			"workspace_private_endpoint_id": workspacePrivateEndpointId,
		})
	}

	return results
}
