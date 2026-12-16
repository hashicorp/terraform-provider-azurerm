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
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-07-01/managednamespaces"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	containersclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/client"
)

func (r Resource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			var model KubernetesManagedNamespaceResourceModel
			if err := metadata.Decode(&model); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			subscriptionId := account.From(metadata.Client).SubscriptionId

			client := containersclient.From(metadata.Client).KubernetesManagedNamespacesClient
			kubernetesClusterId, err := commonids.ParseKubernetesClusterID(model.KubernetesClusterID)
			if err != nil {
				return err
			}

			id := managednamespaces.NewManagedNamespaceID(subscriptionId, kubernetesClusterId.ResourceGroupName, kubernetesClusterId.ManagedClusterName, model.Name)

			if !features.From(metadata.Client).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
				existing, err := client.Get(ctx, id)
				if err != nil {
					if !response.WasNotFound(existing.HttpResponse) {
						return fmt.Errorf("checking for the presence of an existing %s: %+v", id, err)
					}
				}
				if !response.WasNotFound(existing.HttpResponse) {
					return metadata.ResourceRequiresImport(r.ResourceType(), id)
				}
			}

			payload := managednamespaces.ManagedNamespace{
				Location: location.Normalize(model.Location),
				Tags:     pointer.To(model.Tags),
				Properties: &managednamespaces.NamespaceProperties{
					Annotations:          pointer.To(model.Annotations),
					DefaultNetworkPolicy: expandNetworkPolicy(model.NetworkPolicy),
					DefaultResourceQuota: expandDefaultResourceQuota(model.ResourceQuota),
				},
			}

			if model.AdoptionPolicy != "" {
				payload.Properties.AdoptionPolicy = pointer.ToEnum[managednamespaces.AdoptionPolicy](model.AdoptionPolicy)
			}

			if model.DeletePolicy != "" {
				payload.Properties.DeletePolicy = pointer.ToEnum[managednamespaces.DeletePolicy](model.DeletePolicy)
			}

			if err := client.CreateOrUpdateCallbackThenPoll(ctx, id, payload, metadata.SetIDCallback(&id)); err != nil {
				return fmt.Errorf("creating %s: %+v", id, err)
			}

			metadata.SetID(id)
			return nil
		},
	}
}
