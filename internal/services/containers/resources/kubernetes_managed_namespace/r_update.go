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

			if metadata.ResourceData.HasChange("resource_quota") {
				quota := config.ResourceQuota[0]
				if payload.Properties == nil {
					payload.Properties = &managednamespaces.NamespaceProperties{}
				}
				payload.Properties.DefaultResourceQuota = &managednamespaces.ResourceQuota{
					CpuRequest:    pointer.To(quota.CPURequest),
					CpuLimit:      pointer.To(quota.CPULimit),
					MemoryRequest: pointer.To(quota.MemoryRequest),
					MemoryLimit:   pointer.To(quota.MemoryLimit),
				}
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
