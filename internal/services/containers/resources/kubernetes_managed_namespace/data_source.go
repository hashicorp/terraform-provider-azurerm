// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_managed_namespace

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-07-01/managednamespaces"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	containersclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

var _ sdk.DataSource = DataSource{}

type DataSource struct{}

type KubernetesManagedNamespaceDataSourceModel struct {
	Name                string            `tfschema:"name"`
	Location            string            `tfschema:"location"`
	KubernetesClusterID string            `tfschema:"kubernetes_cluster_id"`
	ResourceQuota       []ResourceQuota   `tfschema:"resource_quota"`
	AdoptionPolicy      string            `tfschema:"adoption_policy"`
	Annotations         map[string]string `tfschema:"annotations"`
	DeletePolicy        string            `tfschema:"delete_policy"`
	NetworkPolicy       []NetworkPolicy   `tfschema:"network_policy"`
	Tags                map[string]string `tfschema:"tags"`
}

func (d DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"kubernetes_cluster_id": {
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: commonids.ValidateKubernetesClusterID,
		},
	}
}

func (d DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{

		"adoption_policy": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"annotations": {
			Type:     pluginsdk.TypeMap,
			Computed: true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"delete_policy": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"location": commonschema.LocationComputed(),

		"network_policy": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"egress": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
					"ingress": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
				},
			},
		},

		"resource_quota": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"cpu_request": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
					"cpu_limit": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
					"memory_request": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
					"memory_limit": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
				},
			},
		},

		"tags": commonschema.TagsDataSource(),
	}
}

func (d DataSource) ModelObject() any {
	return &KubernetesManagedNamespaceDataSourceModel{}
}

func (d DataSource) ResourceType() string {
	return "azurerm_kubernetes_managed_namespace"
}

func (d DataSource) Description() string {
	return "Use this data source to access information about an existing Managed Kubernetes Namespace."
}

func (d DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := containersclient.From(metadata.Client).KubernetesManagedNamespacesClient
			subscriptionId := account.From(metadata.Client).SubscriptionId

			var state KubernetesManagedNamespaceDataSourceModel
			if err := metadata.Decode(&state); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			kubernetesClusterId, err := commonids.ParseKubernetesClusterID(state.KubernetesClusterID)
			if err != nil {
				return err
			}

			id := managednamespaces.NewManagedNamespaceID(subscriptionId, kubernetesClusterId.ResourceGroupName, kubernetesClusterId.ManagedClusterName, state.Name)

			resp, err := client.Get(ctx, id)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return fmt.Errorf("%s was not found", id)
				}
				return fmt.Errorf("retrieving %s: %v", id, err)
			}

			metadata.SetID(id)

			if model := resp.Model; model != nil {
				state.Location = location.Normalize(model.Location)
				state.Tags = pointer.From(model.Tags)

				if props := model.Properties; props != nil {
					state.AdoptionPolicy = string(pointer.From(props.AdoptionPolicy))
					state.Annotations = pointer.From(props.Annotations)
					state.DeletePolicy = string(pointer.From(props.DeletePolicy))
					state.NetworkPolicy = flattenNetworkPolicy(props.DefaultNetworkPolicy)
					state.ResourceQuota = flattenDefaultResourceQuota(props.DefaultResourceQuota)
				}
			}
			return metadata.Encode(&state)
		},
	}
}
