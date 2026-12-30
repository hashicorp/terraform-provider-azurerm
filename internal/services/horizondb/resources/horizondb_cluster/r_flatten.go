// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package horizondb_cluster

import (
	"context"
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/keyvault"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/horizondb/2026-10-01-preview/clusters"
	"github.com/hashicorp/go-azure-sdk/resource-manager/horizondb/2026-10-01-preview/pools"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	horizondbclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/horizondb/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (Resource) flatten(metadata sdk.ResourceMetaData, id *clusters.ClusterId, model *clusters.Cluster, pool *pools.Pool, administratorLogin string) error {
	if model == nil || model.Properties == nil {
		return nil
	}

	var previous HorizondbClusterResourceModel
	if err := metadata.Decode(&previous); err != nil {
		return fmt.Errorf("decoding: %+v", err)
	}

	props := model.Properties
	state := HorizondbClusterResourceModel{
		Name:                           id.ClusterName,
		ResourceGroupName:              id.ResourceGroupName,
		Location:                       location.Normalize(model.Location),
		PostgresqlVersion:              pointer.FromEnum(props.PostgreSqlVersion),
		AdministratorLogin:             administratorLogin,
		AdministratorPassword:          previous.AdministratorPassword,
		AdministratorPasswordWOVersion: int64(metadata.ResourceData.Get("administrator_password_wo_version").(int)),
		Tags:                           pointer.From(model.Tags),
	}

	if props.Network != nil && props.Network.PublicAccess != nil {
		state.PublicNetworkAccess = pointer.FromEnum(props.Network.PublicAccess)
	}

	if props.Backup != nil {
		state.BackupRetentionInDays = pointer.From(props.Backup.RetentionDays)
		state.GeoRedundantBackupEnabled = props.Backup.GeoRedundancy == clusters.GeoRedundancyStateEnabled
	}

	if encryption := props.DataEncryption; encryption != nil && pointer.From(encryption.Type) == clusters.HorizonDbClusterDataEncryptionTypeAzureKeyVault {
		identityId, err := commonids.ParseUserAssignedIdentityIDInsensitively(pointer.From(encryption.PrimaryUserAssignedIdentityId))
		if err != nil {
			return err
		}

		keyId, err := keyvault.ParseNestedItemID(pointer.From(encryption.PrimaryKeyUri), keyvault.VersionTypeVersionless, keyvault.NestedItemTypeKey)
		if err != nil {
			return err
		}

		state.CustomerManagedKey = []HorizondbClusterCustomerManagedKey{{
			KeyVaultKeyId:          keyId.VersionlessID(),
			UserAssignedIdentityId: identityId.ID(),
		}}
	}

	flattenedIdentity, err := identity.FlattenUserAssignedMapToModel(model.Identity)
	if err != nil {
		return fmt.Errorf("flattening `identity`: %+v", err)
	}
	state.Identity = pointer.From(flattenedIdentity)

	if pointer.From(props.CreationMode) == clusters.ClusterCreateModePointInTimeRestore {
		restore := HorizondbClusterPointInTimeRestore{
			SourceHorizondbClusterId: pointer.From(props.CreationSourceClusterResourceId),
			SourceLocation:           location.Normalize(pointer.From(props.CreationSourceClusterLocation)),
			PointInTimeUtc:           pointer.From(props.PointInTimeUtc),
		}

		// Azure can omit creation-time restore metadata from GET responses.
		if len(previous.PointInTimeRestore) > 0 {
			if restore.SourceHorizondbClusterId == "" {
				restore.SourceHorizondbClusterId = previous.PointInTimeRestore[0].SourceHorizondbClusterId
			}
			if restore.SourceLocation == "" {
				restore.SourceLocation = location.Normalize(previous.PointInTimeRestore[0].SourceLocation)
			}
			if restore.PointInTimeUtc == "" {
				restore.PointInTimeUtc = previous.PointInTimeRestore[0].PointInTimeUtc
			}
		}

		if restore.SourceHorizondbClusterId != "" || len(previous.PointInTimeRestore) > 0 {
			sourceId, err := clusters.ParseClusterIDInsensitively(restore.SourceHorizondbClusterId)
			if err != nil {
				return err
			}
			restore.SourceHorizondbClusterId = sourceId.ID()
			state.PointInTimeRestore = []HorizondbClusterPointInTimeRestore{restore}
		}
	}

	state.ReadWritePool, err = flattenHorizondbClusterPool(pool)
	if err != nil {
		return err
	}

	if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, id); err != nil {
		return err
	}

	return metadata.Encode(&state)
}

func flattenHorizondbClusterPool(model *pools.Pool) ([]HorizondbClusterPool, error) {
	if model == nil {
		return []HorizondbClusterPool{}, nil
	}

	id, err := pools.ParsePoolIDInsensitively(pointer.From(model.Id))
	if err != nil {
		return []HorizondbClusterPool{}, err
	}

	props := model.Properties
	if props == nil {
		return []HorizondbClusterPool{}, nil
	}

	return []HorizondbClusterPool{{
		Name:                 id.PoolName,
		Id:                   id.ID(),
		NodeCount:            props.NodeCount,
		HighAvailabilityMode: string(props.HighAvailability.Mode),
		Compute: []HorizondbClusterPoolCompute{{
			Processor:  string(props.ComputeModel.ComputeProcessor),
			Generation: props.ComputeModel.ComputeGeneration,
			VCores:     props.ComputeModel.VCores,
		}},
	}}, nil
}

func readHorizondbClusterPool(ctx context.Context, metadata sdk.ResourceMetaData, id clusters.ClusterId, cluster *clusters.Cluster) (*pools.Pool, error) {
	if cluster == nil || cluster.Properties == nil {
		return nil, fmt.Errorf("retrieving %s: cluster properties are missing", id)
	}

	poolId, err := pools.ParsePoolIDInsensitively(pointer.From(cluster.Properties.ReadWritePool.DesignatedPoolResourceId))
	if err != nil {
		return nil, err
	}

	result, err := horizondbclient.From(metadata.Client).PoolsClient.Get(ctx, *poolId)
	if err != nil {
		return nil, fmt.Errorf("retrieving designated read/write pool %s: %+v", poolId, err)
	}

	if _, err := flattenHorizondbClusterPool(result.Model); err != nil {
		return nil, err
	}
	return result.Model, nil
}
