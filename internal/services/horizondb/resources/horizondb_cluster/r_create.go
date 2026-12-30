// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package horizondb_cluster

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/horizondb/2026-10-01-preview/clusters"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/locks"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	horizondbclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/horizondb/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 60 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			var state HorizondbClusterResourceModel
			if err := metadata.Decode(&state); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			id := clusters.NewClusterID(account.From(metadata.Client).SubscriptionId, state.ResourceGroupName, state.Name)
			// Pool changes also put the cluster into Updating, so serialize mutations using the cluster ID.
			lockId := strings.ToLower(id.ID())
			locks.ByID(lockId)
			defer locks.UnlockByID(lockId)

			client := horizondbclient.From(metadata.Client).ClustersClient
			if !features.From(metadata.Client).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
				existing, err := client.Get(ctx, id)
				if err != nil && !response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("checking for presence of existing %s: %+v", id, err)
				}
				if !response.WasNotFound(existing.HttpResponse) {
					return metadata.ResourceRequiresImport(r.ResourceType(), id)
				}
			}

			geoRedundancy := clusters.GeoRedundancyStateDisabled
			if state.GeoRedundantBackupEnabled {
				geoRedundancy = clusters.GeoRedundancyStateEnabled
			}

			payload := clusters.Cluster{
				Location: location.Normalize(state.Location),
				Tags:     pointer.To(state.Tags),
				Properties: &clusters.ClusterProperties{
					CreationMode: pointer.To(clusters.ClusterCreateModeCreate),
					Network:      &clusters.Network{PublicAccess: pointer.ToEnum[clusters.PublicNetworkAccessState](state.PublicNetworkAccess)},
					Backup: &clusters.BackupProperties{
						GeoRedundancy: geoRedundancy,
						RetentionDays: pointer.To(state.BackupRetentionInDays),
					},
				},
			}

			if len(state.CustomerManagedKey) > 0 {
				key := state.CustomerManagedKey[0]
				payload.Properties.DataEncryption = &clusters.HorizonDbClusterDataEncryption{
					Type:                          pointer.To(clusters.HorizonDbClusterDataEncryptionTypeAzureKeyVault),
					PrimaryKeyUri:                 pointer.To(key.KeyVaultKeyId),
					PrimaryUserAssignedIdentityId: pointer.To(key.UserAssignedIdentityId),
				}
			}

			if len(state.Identity) > 0 {
				expanded, err := identity.ExpandUserAssignedMapFromModel(state.Identity)
				if err != nil {
					return fmt.Errorf("expanding `identity`: %+v", err)
				}
				payload.Identity = expanded
			}

			if len(state.PointInTimeRestore) == 0 {
				payload.Properties.PostgreSqlVersion = pointer.ToEnum[clusters.PostgreSqlVersion](state.PostgresqlVersion)
			} else {
				payload.Properties.CreationMode = pointer.To(clusters.ClusterCreateModePointInTimeRestore)
				restore := state.PointInTimeRestore[0]
				payload.Properties.CreationSourceClusterResourceId = pointer.To(restore.SourceHorizondbClusterId)
				payload.Properties.PointInTimeUtc = pointer.To(restore.PointInTimeUtc)
				if restore.SourceLocation != "" {
					payload.Properties.CreationSourceClusterLocation = pointer.To(location.Normalize(restore.SourceLocation))
				}
			}

			if err := client.CreateOrReplaceCallbackThenPoll(ctx, id, payload, metadata.SetIDAndIdentityCallback(&id)); err != nil {
				return fmt.Errorf("creating %s: %+v", id, err)
			}

			metadata.SetID(id)
			if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, &id); err != nil {
				return err
			}

			if err := createHorizondbClusterPool(ctx, metadata, id, state.ReadWritePool[0]); err != nil {
				return err
			}

			return createHorizondbClusterPasswordAuthentication(ctx, metadata, id, state)
		},
	}
}
