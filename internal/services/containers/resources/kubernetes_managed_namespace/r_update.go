// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_managed_namespace

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-07-01/managednamespaces"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	containersclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/client"
)

func (r Resource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := containersclient.From(metadata.Client).KubernetesManagedNamespacesClient

			id, err := managednamespaces.ParseManagedNamespaceID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			var config KubernetesManagedNamespaceResourceModel
			if err := metadata.Decode(&config); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			existing, err := client.Get(ctx, *id)
			if err != nil {
				return fmt.Errorf("retrieving existing %s: %+v", *id, err)
			}
			if existing.Model == nil {
				return fmt.Errorf("retrieving existing %s: properties was nil", *id)
			}

			payload := *existing.Model
			if payload.Properties == nil {
				payload.Properties = &managednamespaces.NamespaceProperties{}
			}

			if metadata.ResourceData.HasChange("adoption_policy") {
				payload.Properties.AdoptionPolicy = pointer.ToEnum[managednamespaces.AdoptionPolicy](config.AdoptionPolicy)
			}

			if metadata.ResourceData.HasChange("annotations") {
				payload.Properties.Annotations = pointer.To(config.Annotations)
			}

			if metadata.ResourceData.HasChange("delete_policy") {
				payload.Properties.DeletePolicy = pointer.ToEnum[managednamespaces.DeletePolicy](config.DeletePolicy)
			}

			if metadata.ResourceData.HasChange("network_policy") {
				payload.Properties.DefaultNetworkPolicy = expandNetworkPolicy(config.NetworkPolicy)
			}

			if metadata.ResourceData.HasChange("resource_quota") {
				payload.Properties.DefaultResourceQuota = expandDefaultResourceQuota(config.ResourceQuota)
			}

			if metadata.ResourceData.HasChange("tags") {
				payload.Tags = pointer.To(config.Tags)
			}

			if err := client.CreateOrUpdateThenPoll(ctx, *id, payload); err != nil {
				return fmt.Errorf("updating %s: %+v", *id, err)
			}
			return nil
		},
	}
}
