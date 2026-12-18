// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_cluster

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/hcpopenshiftclusters"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	redhatopenshiftclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/redhatopenshift/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 60 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := redhatopenshiftclient.From(metadata.Client).HcpOpenShiftClustersClient
			subscriptionId := account.From(metadata.Client).SubscriptionId

			var config RedHatHcpOpenShiftClusterModel
			if err := metadata.Decode(&config); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			id := hcpopenshiftclusters.NewHcpOpenShiftClusterID(subscriptionId, config.ResourceGroup, config.Name)

			if !features.From(metadata.Client).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
				existing, err := client.Get(ctx, id)
				if err != nil && !response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("checking for presence of existing %s: %+v", id, err)
				}
				if !response.WasNotFound(existing.HttpResponse) {
					return metadata.ResourceRequiresImport(r.ResourceType(), id)
				}
			}

			cryptoRestrictions := string(hcpopenshiftclusters.CryptoRestrictionsNone)
			if config.CryptoRestrictions != "" {
				cryptoRestrictions = config.CryptoRestrictions
			}

			parameters := hcpopenshiftclusters.HcpOpenShiftCluster{
				Location: location.Normalize(config.Location),
				Properties: &hcpopenshiftclusters.HcpOpenShiftClusterProperties{
					Api:                     expandHcpOpenShiftClusterApi(config.Api),
					Autoscaling:             expandHcpOpenShiftClusterAutoscaling(config.Autoscaling),
					ClusterImageRegistry:    expandHcpOpenShiftClusterImageRegistry(config.ClusterImageRegistry),
					CryptoRestrictions:      pointer.ToEnum[hcpopenshiftclusters.CryptoRestrictions](cryptoRestrictions),
					Dns:                     expandHcpOpenShiftClusterDns(config.Dns),
					Etcd:                    expandHcpOpenShiftClusterEtcd(config.Etcd),
					ImageDigestMirrors:      expandHcpOpenShiftClusterImageDigestMirrors(config.ImageDigestMirrors),
					Ingress:                 expandHcpOpenShiftClusterIngress(config.Ingress),
					Network:                 expandHcpOpenShiftClusterNetwork(config.Network),
					NodeDrainTimeoutMinutes: pointer.To(config.NodeDrainTimeoutInMinutes),
					Platform:                expandHcpOpenShiftClusterPlatform(config.Platform),
					Version:                 expandHcpOpenShiftClusterVersion(config.Version),
				},
				Tags: pointer.To(config.Tags),
			}

			expandedIdentity, err := identity.ExpandLegacySystemAndUserAssignedMapFromModel(config.Identity)
			if err != nil {
				return fmt.Errorf("expanding `identity`: %+v", err)
			}
			parameters.Identity = expandedIdentity

			if err := client.CreateOrUpdateCallbackThenPoll(ctx, id, parameters, metadata.SetIDAndIdentityCallback(&id)); err != nil {
				return fmt.Errorf("creating %s: %+v", id, err)
			}

			metadata.SetID(id)
			return pluginsdk.SetResourceIdentityData(metadata.ResourceData, &id)
		},
	}
}
