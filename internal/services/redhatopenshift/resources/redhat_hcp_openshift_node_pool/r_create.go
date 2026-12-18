// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_node_pool

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/hcpopenshiftclusters"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/nodepools"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	redhatopenshiftclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/redhatopenshift/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 60 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			var config RedHatHcpOpenShiftNodePoolModel
			if err := metadata.Decode(&config); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			parent, err := hcpopenshiftclusters.ParseHcpOpenShiftClusterID(config.ClusterId)
			if err != nil {
				return err
			}

			id := nodepools.NewNodePoolID(parent.SubscriptionId, parent.ResourceGroupName, parent.HcpOpenShiftClusterName, config.Name)
			client := redhatopenshiftclient.From(metadata.Client).NodePoolsClient

			if !features.From(metadata.Client).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
				existing, err := client.Get(ctx, id)
				if err != nil && !response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("checking for presence of existing %s: %+v", id, err)
				}
				if !response.WasNotFound(existing.HttpResponse) {
					return metadata.ResourceRequiresImport(r.ResourceType(), id)
				}
			}

			cluster, err := redhatopenshiftclient.From(metadata.Client).HcpOpenShiftClustersClient.Get(ctx, *parent)
			if err != nil {
				return fmt.Errorf("retrieving %s: %+v", parent, err)
			}

			parameters := nodepools.NodePool{
				Location: location.Normalize(cluster.Model.Location),
				Properties: &nodepools.NodePoolProperties{
					AutoRepair:              pointer.To(config.AutoRepairEnabled),
					AutoScaling:             expandHcpOpenShiftNodePoolAutoScaling(config.AutoScaling),
					Labels:                  expandHcpOpenShiftNodePoolLabels(config.Labels),
					NodeDrainTimeoutMinutes: pointer.To(config.NodeDrainTimeoutInMinutes),
					Platform:                expandHcpOpenShiftNodePoolPlatform(config.Platform),
					Taints:                  expandHcpOpenShiftNodePoolTaints(config.Taints),
					Version:                 expandHcpOpenShiftNodePoolVersion(config.Version),
				},
				Tags: pointer.To(config.Tags),
			}

			if len(config.AutoScaling) == 0 && !metadata.ResourceData.GetRawConfig().GetAttr("replicas").IsNull() {
				parameters.Properties.Replicas = pointer.To(config.Replicas)
			}

			if err := client.CreateOrUpdateCallbackThenPoll(ctx, id, parameters, metadata.SetIDAndIdentityCallback(&id)); err != nil {
				return fmt.Errorf("creating %s: %+v", id, err)
			}

			metadata.SetID(id)
			return pluginsdk.SetResourceIdentityData(metadata.ResourceData, &id)
		},
	}
}
