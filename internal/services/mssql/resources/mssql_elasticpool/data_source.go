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
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/elasticpools"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	mssqlclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssql/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type MsSqlElasticPoolDataSourceModel struct {
	Name                         string            `tfschema:"name"`
	ResourceGroupName            string            `tfschema:"resource_group_name"`
	ServerName                   string            `tfschema:"server_name"`
	Location                     string            `tfschema:"location"`
	MaxSizeBytes                 int64             `tfschema:"max_size_bytes"`
	MaxSizeGB                    float64           `tfschema:"max_size_gb"`
	PerDbMinCapacity             int64             `tfschema:"per_db_min_capacity"`
	PerDbMaxCapacity             int64             `tfschema:"per_db_max_capacity"`
	Sku                          []SkuModel        `tfschema:"sku"`
	ZoneRedundant                bool              `tfschema:"zone_redundant"`
	LicenseType                  string            `tfschema:"license_type"`
	EnclaveType                  string            `tfschema:"enclave_type"`
	HighAvailabilityReplicaCount int64             `tfschema:"high_availability_replica_count"`
	Tags                         map[string]string `tfschema:"tags"`
}

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

func (d DataSource) ResourceType() string {
	return "azurerm_mssql_elasticpool"
}

func (d DataSource) Description() string {
	return "Use this data source to access information about an existing SQL elastic pool."
}

func (d DataSource) ModelObject() any {
	return &MsSqlElasticPoolDataSourceModel{}
}

func (d DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name of the elastic pool.",
			Type:        pluginsdk.TypeString,
			Required:    true,
		},

		"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

		"server_name": {
			Description: "The name of the SQL Server which contains the elastic pool.",
			Type:        pluginsdk.TypeString,
			Required:    true,
		},
	}
}

func (d DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"location": commonschema.LocationComputed(),

		"max_size_bytes": {
			Description: "The max data size of the elastic pool in bytes.",
			Type:        pluginsdk.TypeInt,
			Computed:    true,
		},

		"max_size_gb": {
			Description: "The max data size of the elastic pool in gigabytes.",
			Type:        pluginsdk.TypeFloat,
			Computed:    true,
		},

		"per_db_min_capacity": {
			Description: "The minimum capacity all databases are guaranteed.",
			Type:        pluginsdk.TypeInt,
			Computed:    true,
		},

		"per_db_max_capacity": {
			Description: "The maximum capacity any one database can consume.",
			Type:        pluginsdk.TypeInt,
			Computed:    true,
		},

		"sku": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "The SKU Name for this Elasticpool.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"capacity": {
						Description: "The scale up/out capacity, representing server's compute units.",
						Type:        pluginsdk.TypeInt,
						Computed:    true,
					},

					"tier": {
						Description: "The tier of the particular SKU.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"family": {
						Description: "The `family` of hardware.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"zone_redundant": {
			Description: "Whether this elastic pool is zone redundant.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},

		"license_type": {
			Description: "The license type to apply for this elastic pool.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"enclave_type": {
			Description: "The type of enclave being used by the elastic pool.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"high_availability_replica_count": {
			Description: "The number of high availability replicas for the elastic pool.",
			Type:        pluginsdk.TypeInt,
			Computed:    true,
		},

		"tags": commonschema.TagsDataSource(),
	}
}

func (d DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := mssqlclient.From(metadata.Client).ElasticPoolsClient
			subscriptionId := account.From(metadata.Client).SubscriptionId

			var state MsSqlElasticPoolDataSourceModel
			if err := metadata.Decode(&state); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			id := commonids.NewSqlElasticPoolID(subscriptionId, state.ResourceGroupName, state.ServerName, state.Name)

			resp, err := client.Get(ctx, id)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return fmt.Errorf("%s was not found", id)
				}

				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			metadata.SetID(id)

			if model := resp.Model; model != nil {
				state.Name = id.ElasticPoolName
				state.ResourceGroupName = id.ResourceGroupName
				state.ServerName = id.ServerName
				state.Location = location.Normalize(model.Location)
				state.Sku = flattenSku(model.Sku)
				state.Tags = pointer.From(model.Tags)

				if props := model.Properties; props != nil {
					state.MaxSizeBytes = pointer.From(props.MaxSizeBytes)
					state.MaxSizeGB = float64(state.MaxSizeBytes / int64(1073741824))
					state.ZoneRedundant = pointer.From(props.ZoneRedundant)
					state.LicenseType = pointer.FromEnum(props.LicenseType)

					if perDbSettings := props.PerDatabaseSettings; perDbSettings != nil {
						state.PerDbMinCapacity = int64(pointer.From(perDbSettings.MinCapacity))
						state.PerDbMaxCapacity = int64(pointer.From(perDbSettings.MaxCapacity))
					}

					state.EnclaveType = ""
					if props.PreferredEnclaveType != nil && *props.PreferredEnclaveType != elasticpools.AlwaysEncryptedEnclaveTypeDefault {
						state.EnclaveType = string(elasticpools.AlwaysEncryptedEnclaveTypeVBS)
					}

					state.HighAvailabilityReplicaCount = pointer.From(props.HighAvailabilityReplicaCount)
				}
			}

			return metadata.Encode(&state)
		},
	}
}
