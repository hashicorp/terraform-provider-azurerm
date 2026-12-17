// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_elasticpool

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/maintenance/2023-04-01/publicmaintenanceconfigurations"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/elasticpools"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	mssqlclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssql/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := mssqlclient.From(metadata.Client).ElasticPoolsClient
			subscriptionId := account.From(metadata.Client).SubscriptionId

			var model MsSqlElasticPoolModel
			if err := metadata.Decode(&model); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			id := commonids.NewSqlElasticPoolID(subscriptionId, model.ResourceGroupName, model.ServerName, model.Name)

			if !features.From(metadata.Client).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
				existing, err := client.Get(ctx, id)
				if err != nil {
					if !response.WasNotFound(existing.HttpResponse) {
						return fmt.Errorf("checking for existing %s: %+v", id, err)
					}
				}

				if !response.WasNotFound(existing.HttpResponse) {
					return metadata.ResourceRequiresImport(r.ResourceType(), id)
				}
			}

			maintenanceConfigId := publicmaintenanceconfigurations.NewPublicMaintenanceConfigurationID(subscriptionId, model.MaintenanceConfigurationName)

			tags := model.Tags
			if tags == nil {
				tags = map[string]string{}
			}

			elasticPool := elasticpools.ElasticPool{
				Name:     pointer.To(id.ElasticPoolName),
				Location: location.Normalize(model.Location),
				Sku:      expandSku(model.Sku),
				Tags:     pointer.To(tags),
				Properties: &elasticpools.ElasticPoolProperties{
					LicenseType:                pointer.ToEnum[elasticpools.ElasticPoolLicenseType](model.LicenseType),
					PerDatabaseSettings:        expandPerDatabaseSettings(model.PerDatabaseSettings),
					ZoneRedundant:              pointer.To(model.ZoneRedundant),
					MaintenanceConfigurationId: pointer.To(maintenanceConfigId.ID()),
				},
			}

			if !pluginsdk.IsExplicitlyNullInConfig(metadata.ResourceData, "high_availability_replica_count") {
				elasticPool.Properties.HighAvailabilityReplicaCount = pointer.To(model.HighAvailabilityReplicaCount)
			}

			// NOTE: The service default is actually nil/empty which indicates enclave is disabled. the value `Default` is NOT the default.
			if model.EnclaveType != "" {
				elasticPool.Properties.PreferredEnclaveType = pointer.ToEnum[elasticpools.AlwaysEncryptedEnclaveType](model.EnclaveType)
			}

			if model.MaxSizeGB > 0 {
				maxSizeBytes := model.MaxSizeGB * 1073741824
				elasticPool.Properties.MaxSizeBytes = pointer.To(int64(maxSizeBytes))
			} else if model.MaxSizeBytes > 0 {
				elasticPool.Properties.MaxSizeBytes = pointer.To(model.MaxSizeBytes)
			}

			if err := client.CreateOrUpdateCallbackThenPoll(ctx, id, elasticPool, metadata.SetIDAndIdentityCallback(&id)); err != nil {
				return fmt.Errorf("creating %s: %+v", id, err)
			}

			metadata.SetID(id)
			return pluginsdk.SetResourceIdentityData(metadata.ResourceData, &id)
		},
	}
}

func expandPerDatabaseSettings(input []PerDatabaseSettingsModel) *elasticpools.ElasticPoolPerDatabaseSettings {
	if len(input) == 0 {
		return nil
	}

	setting := input[0]
	return &elasticpools.ElasticPoolPerDatabaseSettings{
		MinCapacity: pointer.To(setting.MinCapacity),
		MaxCapacity: pointer.To(setting.MaxCapacity),
	}
}

func expandSku(input []SkuModel) *elasticpools.Sku {
	if len(input) == 0 {
		return nil
	}

	sku := input[0]
	return &elasticpools.Sku{
		Name:     sku.Name,
		Tier:     pointer.To(sku.Tier),
		Family:   pointer.To(sku.Family),
		Capacity: pointer.To(sku.Capacity),
	}
}
