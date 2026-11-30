// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_manager

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2024-04-01/fleets"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	containersclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

var _ sdk.DataSource = DataSource{}

type DataSource struct{}

type KubernetesFleetManagerDataSourceModel struct {
	Location          string                   `tfschema:"location"`
	Name              string                   `tfschema:"name"`
	ResourceGroupName string                   `tfschema:"resource_group_name"`
	HubProfile        []FleetManagerHubProfile `tfschema:"hub_profile"`
	Tags              map[string]any           `tfschema:"tags"`
}

func (DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of this Kubernetes Fleet Manager.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},
		"resource_group_name": commonschema.ResourceGroupNameForDataSource(),
	}
}

func (DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"hub_profile": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"agent_profile": {
						Type:     pluginsdk.TypeList,
						Computed: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"subnet_id": {
									Type:     pluginsdk.TypeString,
									Computed: true,
								},
								"virtual_machine_size": {
									Type:     pluginsdk.TypeString,
									Computed: true,
								},
							},
						},
					},
					"api_server_access_profile": {
						Type:     pluginsdk.TypeList,
						Computed: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"private_cluster_enabled": {
									Type:     pluginsdk.TypeBool,
									Computed: true,
								},
							},
						},
					},
					"dns_prefix": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
					"fqdn": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
					"kubernetes_version": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
					"portal_fqdn": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
				},
			},
		},
		"location": commonschema.LocationComputed(),
		"tags":     commonschema.TagsDataSource(),
	}
}

func (DataSource) ModelObject() any {
	return &KubernetesFleetManagerDataSourceModel{}
}

func (DataSource) ResourceType() string {
	return "azurerm_kubernetes_fleet_manager"
}

func (DataSource) Description() string {
	return "Use this data source to access information about an existing Kubernetes Fleet Manager."
}

func (DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := containersclient.AutoFrom(metadata.Client).V20240401.Fleets
			subscriptionId := account.From(metadata.Client).SubscriptionId

			var state KubernetesFleetManagerDataSourceModel
			if err := metadata.Decode(&state); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			id := fleets.NewFleetID(subscriptionId, state.ResourceGroupName, state.Name)

			resp, err := client.Get(ctx, id)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return fmt.Errorf("%s was not found", id)
				}

				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			metadata.SetID(id)

			if model := resp.Model; model != nil {
				if err := mapFleetToKubernetesFleetManagerDataSourceModel(*model, &state); err != nil {
					return err
				}
			}

			return metadata.Encode(&state)
		},
	}
}

func mapFleetToKubernetesFleetManagerDataSourceModel(input fleets.Fleet, output *KubernetesFleetManagerDataSourceModel) error {
	output.Location = location.Normalize(input.Location)
	output.Tags = tags.Flatten(input.Tags)

	if input.Properties == nil {
		input.Properties = &fleets.FleetProperties{}
	}

	hubProfile, err := flattenFleetManagerHubProfile(input.Properties.HubProfile)
	if err != nil {
		return err
	}
	output.HubProfile = hubProfile
	return nil
}
