// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_database

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/databases"
	mssqlclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssql/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/mssql/resources/mssql_database/migration"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

//go:generate go run ../../../../tools/generator-tests resourceidentity -resource-name mssql_database -service-package-name mssql -properties "name" -compare-values "resource_group_name:server_id,server_name:server_id"

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages an MS SQL Database.",
		Create:      resourceMsSqlDatabaseCreate,
		Read:        resourceMsSqlDatabaseRead,
		Update:      resourceMsSqlDatabaseUpdate,
		Delete:      resourceMsSqlDatabaseDelete,

		Importer: pluginsdk.ImporterValidatingIdentityThen(&commonids.SqlDatabaseId{}, resourceMsSqlDatabaseImporter),

		Identity: &pluginsdk.ResourceIdentity{
			SchemaFunc: pluginsdk.GenerateIdentitySchema(&commonids.SqlDatabaseId{}),
		},

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(60 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(60 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(60 * time.Minute),
		},

		SchemaVersion: 1,
		StateUpgraders: pluginsdk.StateUpgrades(map[int]pluginsdk.StateUpgrade{
			0: migration.DatabaseV0ToV1{},
		}),

		Schema: resourceMsSqlDatabaseSchema(),

		CustomizeDiff: pluginsdk.CustomDiffWithAll(
			hyperscaleSkuChangeCustomizeDiff,
			pluginsdk.ForceNewIfChange("enclave_type", func(ctx context.Context, old, new, _ any) bool {
				// enclave_type cannot be removed once it has been set
				// but can be changed between VBS and Default...
				// this Diff will not work until 4.0 when we remove
				// the computed property from the field schema.
				if old.(string) != "" && new.(string) == "" {
					return true
				}

				return false
			}),
			func(ctx context.Context, d *pluginsdk.ResourceDiff, meta any) error {
				transparentDataEncryption := d.Get("transparent_data_encryption_enabled").(bool)
				skuName := d.Get("sku_name").(string)

				if !strings.HasPrefix(strings.ToLower(skuName), "dw") && !transparentDataEncryption {
					return errors.New("transparent data encryption can only be disabled on Data Warehouse SKUs")
				}

				// NOTE: VBS enclaves are not supported by DW or DC skus...
				if d.Get("enclave_type").(string) == string(databases.AlwaysEncryptedEnclaveTypeVBS) {
					if strings.HasPrefix(strings.ToLower(skuName), "dw") || strings.Contains(strings.ToLower(skuName), "_dc_") {
						return fmt.Errorf("virtualization based security (VBS) enclaves are not supported for the %q sku", skuName)
					}
				}

				if strings.HasPrefix(strings.ToLower(skuName), "dw") {
					// NOTE: Got `PerDatabaseCMKDWNotSupported` error from API when `sku_name` is set to `DW100c` and `transparent_data_encryption_key_vault_key_id` is specified
					keyVaultKeyId := d.Get("transparent_data_encryption_key_vault_key_id").(string)
					if keyVaultKeyId != "" {
						return errors.New("database-level CMK is not supported for Data Warehouse SKUs")
					}
					// NOTE: Got `InternalServerError` error from API when `sku_name` is set to `DW100c` and `transparent_data_encryption_key_automatic_rotation_enabled` is specified
					if d.Get("transparent_data_encryption_key_automatic_rotation_enabled").(bool) {
						return errors.New("transparent_data_encryption_key_automatic_rotation_enabled should not be specified when using Data Warehouse SKUs")
					}
				}

				return nil
			},
			func(ctx context.Context, d *pluginsdk.ResourceDiff, i any) error {
				if !strings.HasPrefix(d.Get("sku_name").(string), "GP_S_") && !strings.HasPrefix(d.Get("sku_name").(string), "HS_S_") {
					rawConfig := d.GetRawConfig().AsValueMap()
					minCapacityVal := rawConfig["min_capacity"]
					if minCapacityVal.IsKnown() && !minCapacityVal.IsNull() {
						minCapacityValFloat, _ := minCapacityVal.AsBigFloat().Float64()
						if minCapacityValFloat > 0 {
							return errors.New("`min_capacity` should only be specified when using a serverless database")
						}
					}
					autoPauseDelayVal := rawConfig["auto_pause_delay_in_minutes"]
					if autoPauseDelayVal.IsKnown() && !autoPauseDelayVal.IsNull() {
						autoPauseDelayValInt, _ := autoPauseDelayVal.AsBigFloat().Int64()
						if autoPauseDelayValInt > 0 {
							return errors.New("`auto_pause_delay_in_minutes` should only be specified when using a serverless database")
						}
					}
				}
				return nil
			},
		),
	}
}

// hyperscaleSkuChangeCustomizeDiff forces a new resource when a Hyperscale database is moved to a non-Hyperscale
// SKU. A pooled database always uses the `ElasticPool` SKU name, so the tier of the target elastic pool is used
// to decide whether the database remains Hyperscale.
func hyperscaleSkuChangeCustomizeDiff(ctx context.Context, d *pluginsdk.ResourceDiff, meta any) error {
	if !d.HasChange("sku_name") {
		return nil
	}

	oldSku, newSku := d.GetChange("sku_name")
	if !strings.HasPrefix(oldSku.(string), "HS") || strings.HasPrefix(newSku.(string), "HS") {
		return nil
	}

	if strings.EqualFold(newSku.(string), "ElasticPool") {
		// the target elastic pool may be created in the same apply, in which case its tier cannot be determined
		// until apply time - the API will reject the move if the pool is not Hyperscale
		if !d.NewValueKnown("elastic_pool_id") {
			return nil
		}

		if elasticPoolId := d.Get("elastic_pool_id").(string); elasticPoolId != "" {
			id, err := commonids.ParseSqlElasticPoolID(elasticPoolId)
			if err != nil {
				return err
			}

			ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
			defer cancel()

			elasticPool, err := mssqlclient.From(meta).ElasticPoolsClient.Get(ctx, *id)
			if err != nil {
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			if elasticPool.Model != nil && elasticPool.Model.Sku != nil && strings.HasPrefix(elasticPool.Model.Sku.Name, "HS") {
				return nil
			}
		}
	}

	return d.ForceNew("sku_name")
}
