// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_cluster

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/hcpopenshiftclusters"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	redhatopenshiftclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/redhatopenshift/client"
)

func (r Resource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 60 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := redhatopenshiftclient.From(metadata.Client).HcpOpenShiftClustersClient

			id, err := hcpopenshiftclusters.ParseHcpOpenShiftClusterID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			var state RedHatHcpOpenShiftClusterModel
			if err := metadata.Decode(&state); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			existing, err := client.Get(ctx, *id)
			if err != nil {
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}
			if existing.Model == nil {
				return fmt.Errorf("retrieving %s: `model` was nil", id)
			}
			if existing.Model.Properties == nil {
				return fmt.Errorf("retrieving %s: `properties` was nil", id)
			}

			parameters := *existing.Model

			parameters.SystemData = nil
			parameters.Properties.ProvisioningState = nil
			parameters.Properties.Console = nil
			parameters.Properties.Status = nil
			if parameters.Properties.Api != nil {
				parameters.Properties.Api.Url = ""
			}
			if parameters.Properties.Dns != nil {
				parameters.Properties.Dns.BaseDomain = nil
			}
			parameters.Properties.Platform.IssuerURL = ""

			if metadata.ResourceData.HasChange("identity") {
				expandedIdentity, err := identity.ExpandLegacySystemAndUserAssignedMapFromModel(state.Identity)
				if err != nil {
					return fmt.Errorf("expanding `identity`: %+v", err)
				}
				parameters.Identity = expandedIdentity
			}
			if metadata.ResourceData.HasChange("api.0.authorized_cidrs") {
				parameters.Properties.Api = expandHcpOpenShiftClusterApi(state.Api)
			}
			if metadata.ResourceData.HasChange("autoscaling") {
				parameters.Properties.Autoscaling = expandHcpOpenShiftClusterAutoscaling(state.Autoscaling)
			}
			if metadata.ResourceData.HasChange("etcd.0.data_encryption.0.customer_managed.0.key_management_service.0.active_key.0.version") {
				parameters.Properties.Etcd = expandHcpOpenShiftClusterEtcd(state.Etcd)
			}
			if metadata.ResourceData.HasChange("image_digest_mirror") {
				parameters.Properties.ImageDigestMirrors = expandHcpOpenShiftClusterImageDigestMirrors(state.ImageDigestMirrors)
			}
			if metadata.ResourceData.HasChange("node_drain_timeout_in_minutes") {
				parameters.Properties.NodeDrainTimeoutMinutes = pointer.To(state.NodeDrainTimeoutInMinutes)
			}
			if metadata.ResourceData.HasChanges("platform.0.operators_authentication", "platform.0.container_registry") {
				parameters.Properties.Platform = expandHcpOpenShiftClusterPlatform(state.Platform)
			}
			if metadata.ResourceData.HasChange("version") {
				parameters.Properties.Version = expandHcpOpenShiftClusterVersion(state.Version)
			}
			if metadata.ResourceData.HasChange("tags") {
				parameters.Tags = pointer.To(state.Tags)
			}

			if err := client.CreateOrUpdateThenPoll(ctx, *id, parameters); err != nil {
				return fmt.Errorf("updating %s: %+v", id, err)
			}

			return nil
		},
	}
}
