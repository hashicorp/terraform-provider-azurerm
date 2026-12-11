// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package monitor_workspace

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/monitor/2023-04-03/azuremonitorworkspaces"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	monitorclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/monitor/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

type WorkspaceDataSourceModel struct {
	Name                            string                           `tfschema:"name"`
	ResourceGroupName               string                           `tfschema:"resource_group_name"`
	QueryEndpoint                   string                           `tfschema:"query_endpoint"`
	PublicNetworkAccessEnabled      bool                             `tfschema:"public_network_access_enabled"`
	DefaultDataCollectionEndpointId string                           `tfschema:"default_data_collection_endpoint_id"`
	DefaultDataCollectionRuleId     string                           `tfschema:"default_data_collection_rule_id"`
	Location                        string                           `tfschema:"location"`
	Tags                            map[string]string                `tfschema:"tags"`
	PrivateEndpointConnections      []PrivateEndpointConnectionModel `tfschema:"private_endpoint_connections"`
}

func (d DataSource) ModelObject() any {
	return &DataSource{}
}

func (d DataSource) ResourceType() string {
	return "azurerm_monitor_workspace"
}

func (d DataSource) Description() string {
	return "Use this data source to access information about an existing Workspace."
}

func (d DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the Workspace.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"resource_group_name": commonschema.ResourceGroupNameForDataSource(),
	}
}

func (d DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"location": commonschema.LocationComputed(),

		"query_endpoint": {
			Description: "The query endpoint for the Azure Monitor Workspace.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
		"public_network_access_enabled": {
			Description: "Whether network access from public internet to the Workspace are allowed.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},
		"default_data_collection_endpoint_id": {
			Description: "The ID of the managed default Data Collection Endpoint created with the Azure Monitor Workspace.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
		"default_data_collection_rule_id": {
			Description: "The ID of the managed default Data Collection Rule created with the Azure Monitor Workspace.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"private_endpoint_connections": privateEndpointConnectionsSchema(),

		"tags": commonschema.TagsDataSource(),
	}
}

func (d DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := monitorclient.From(metadata.Client).WorkspacesClient
			subscriptionId := account.From(metadata.Client).SubscriptionId

			var state WorkspaceDataSourceModel
			if err := metadata.Decode(&state); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			id := azuremonitorworkspaces.NewAccountID(subscriptionId, state.ResourceGroupName, state.Name)
			resp, err := client.Get(ctx, id)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return fmt.Errorf("%s was not found", id)
				}
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			var enablePublicNetWorkAccess bool
			var loc, queryEndpoint, defaultDataCollectionEndpointId, defaultDataCollectionRuleId string
			var tag map[string]string
			var privateEndpointConnections []PrivateEndpointConnectionModel

			if model := resp.Model; model != nil {
				loc = location.Normalize(model.Location)
				tag = pointer.From(model.Tags)

				if props := model.Properties; props != nil {
					if props.PublicNetworkAccess != nil {
						enablePublicNetWorkAccess = azuremonitorworkspaces.PublicNetworkAccessEnabled == *props.PublicNetworkAccess
					}
					if props.Metrics != nil && props.Metrics.PrometheusQueryEndpoint != nil {
						queryEndpoint = *props.Metrics.PrometheusQueryEndpoint
					}
					if props.DefaultIngestionSettings != nil {
						if props.DefaultIngestionSettings.DataCollectionEndpointResourceId != nil {
							defaultDataCollectionEndpointId = *props.DefaultIngestionSettings.DataCollectionEndpointResourceId
						}
						if props.DefaultIngestionSettings.DataCollectionRuleResourceId != nil {
							defaultDataCollectionRuleId = *props.DefaultIngestionSettings.DataCollectionRuleResourceId
						}
					}

					privateEndpointConnections = flattenPrivateEndpointConnections(props.PrivateEndpointConnections)
				}
			}

			metadata.SetID(id)

			return metadata.Encode(&WorkspaceDataSourceModel{
				Location:                        loc,
				Name:                            id.AccountName,
				PublicNetworkAccessEnabled:      enablePublicNetWorkAccess,
				QueryEndpoint:                   queryEndpoint,
				DefaultDataCollectionEndpointId: defaultDataCollectionEndpointId,
				DefaultDataCollectionRuleId:     defaultDataCollectionRuleId,
				PrivateEndpointConnections:      privateEndpointConnections,
				ResourceGroupName:               id.ResourceGroupName,
				Tags:                            tag,
			})
		},
	}
}
