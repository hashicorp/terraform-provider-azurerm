// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_node_pool

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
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
				return fmt.Errorf("retrieving parent %s: %+v", parent, err)
			}
			if cluster.Model == nil {
				return fmt.Errorf("retrieving parent %s: `model` was nil", parent)
			}
			parameters, err := expandHcpOpenShiftNodePool(config, cluster.Model.Location)
			if err != nil {
				return err
			}
			if metadata.ResourceData.GetRawConfig().GetAttr("replicas").IsNull() {
				parameters.Properties.Replicas = nil
			}
			if err := client.CreateOrUpdateCallbackThenPoll(ctx, id, *parameters, metadata.SetIDAndIdentityCallback(&id)); err != nil {
				return fmt.Errorf("creating %s: %+v", id, err)
			}
			metadata.SetID(id)
			return pluginsdk.SetResourceIdentityData(metadata.ResourceData, &id)
		},
	}
}
