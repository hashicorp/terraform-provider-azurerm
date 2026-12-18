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
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

var _ sdk.DataSource = DataSource{}

type DataSource struct{}

type KubernetesManagedNamespaceDataSourceModel struct {
	Name                string            `tfschema:"name"`
	Location            string            `tfschema:"location"`
	KubernetesClusterID string            `tfschema:"kubernetes_cluster_id"`
	ResourceQuota       []ResourceQuota   `tfschema:"resource_quota"`
	Annotations         map[string]string `tfschema:"annotations"`
	NetworkPolicy       []NetworkPolicy   `tfschema:"network_policy"`
	Tags                map[string]string `tfschema:"tags"`
}

func (d DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of this Kubernetes Managed Namespace.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validate.KubernetesManagedNamespaceName,
		},

		"kubernetes_cluster_id": commonschema.ResourceIDReferenceRequired(&commonids.KubernetesClusterId{}, "Kubernetes Cluster"),
	}
}

func (d DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"annotations": {
			Description: "A mapping of annotations assigned to the Kubernetes Managed Namespace.",
			Type:        pluginsdk.TypeMap,
			Computed:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"location": commonschema.LocationComputed(),

		"network_policy": {
			Description: "The default network policy for the Kubernetes Managed Namespace.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"egress": {
						Description: "The egress policy for the namespace.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
					"ingress": {
						Description: "The ingress policy for the namespace.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"resource_quota": {
			Description: "The default resource quota for the Kubernetes Managed Namespace.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"cpu_request": {
						Description: "The CPU request for the Managed Namespace.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
					"cpu_limit": {
						Description: "The CPU limit for the Managed Namespace.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
					"memory_request": {
						Description: "The memory request for the Managed Namespace.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
					"memory_limit": {
						Description: "The memory limit for the Managed Namespace.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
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
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			metadata.SetID(id)

			if model := resp.Model; model != nil {
				state.Location = location.Normalize(model.Location)
				state.Tags = pointer.From(model.Tags)

				if props := model.Properties; props != nil {
					state.Annotations = pointer.From(props.Annotations)
					state.NetworkPolicy = flattenNetworkPolicy(props.DefaultNetworkPolicy)
					state.ResourceQuota = flattenDefaultResourceQuota(props.DefaultResourceQuota)
				}
			}
			return metadata.Encode(&state)
		},
	}
}
