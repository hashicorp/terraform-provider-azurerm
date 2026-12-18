// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_failover_group

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/failovergroups"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	mssqlclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/mssql/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/mssql/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

type MsSqlFailoverGroupDataSourceModel struct {
	Databases                            []string                                        `tfschema:"databases"`
	Name                                 string                                          `tfschema:"name"`
	PartnerServers                       []PartnerServerDataSourceModel                  `tfschema:"partner_server"`
	ReadonlyEndpointFailurePolicyEnabled bool                                            `tfschema:"readonly_endpoint_failover_policy_enabled"`
	ReadonlyEndpointTargetServerId       string                                          `tfschema:"readonly_endpoint_target_server_id"`
	ServerId                             string                                          `tfschema:"server_id"`
	Tags                                 map[string]string                               `tfschema:"tags"`
	ReadWriteEndpointFailurePolicy       []ReadWriteEndpointFailurePolicyDataSourceModel `tfschema:"read_write_endpoint_failover_policy"`
}

type PartnerServerDataSourceModel struct {
	ID       string `tfschema:"id"`
	Location string `tfschema:"location"`
	Role     string `tfschema:"role"`
}

type ReadWriteEndpointFailurePolicyDataSourceModel struct {
	GraceMinutes int64  `tfschema:"grace_minutes"`
	Mode         string `tfschema:"mode"`
}

var _ sdk.DataSource = DataSource{}

type DataSource struct{}

func (d DataSource) ResourceType() string {
	return "azurerm_mssql_failover_group"
}

func (d DataSource) Description() string {
	return "Use this data source to access information about an existing Microsoft Azure SQL Failover Group."
}

func (d DataSource) ModelObject() any {
	return &MsSqlFailoverGroupDataSourceModel{}
}

func (d DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the Failover Group.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validate.ValidateMsSqlFailoverGroupName,
		},

		"server_id": {
			Description:  "The ID of the primary SQL Server where the Failover Group exists.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.AsGeneratedID(commonids.ParseSqlServerIDInsensitively),
		},
	}
}

func (d DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"partner_server": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"id": {
						Description: "The ID of the partner SQL server.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"location": commonschema.LocationComputed(),

					"role": {
						Description: "The replication role of the partner server.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"databases": {
			Description: "A set of database names in the Failover Group.",
			Type:        pluginsdk.TypeSet,
			Computed:    true,
			Set:         pluginsdk.HashString,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"readonly_endpoint_failover_policy_enabled": {
			Description: "Whether failover is enabled for the readonly endpoint.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},

		"readonly_endpoint_target_server_id": {
			Description: "The ID of the partner SQL server targeted by the read-only endpoint.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"read_write_endpoint_failover_policy": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"mode": {
						Description: "The failover policy of the read-write endpoint for the Failover Group.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
					"grace_minutes": {
						Description: "The grace period in minutes, before failover with data loss is attempted for the read-write endpoint.",
						Type:        pluginsdk.TypeInt,
						Computed:    true,
					},
				},
			},
		},

		"tags": commonschema.TagsDataSource(),
	}
}

func (d DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,

		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := mssqlclient.From(metadata.Client).FailoverGroupsClient
			subscriptionId := account.From(metadata.Client).SubscriptionId

			var state MsSqlFailoverGroupDataSourceModel
			if err := metadata.Decode(&state); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			serverId, err := commonids.ParseSqlServerID(state.ServerId)
			if err != nil {
				return err
			}

			id := failovergroups.NewFailoverGroupID(subscriptionId, serverId.ResourceGroupName, serverId.ServerName, state.Name)

			existing, err := client.Get(ctx, id)
			if err != nil {
				if response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("%s was not found", id)
				}
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			metadata.SetID(id)

			state.Name = id.FailoverGroupName
			state.ServerId = serverId.ID()

			if model := existing.Model; model != nil {
				state.Tags = pointer.From(model.Tags)
				if props := model.Properties; props != nil {
					state.Databases = pointer.From(props.Databases)
					state.PartnerServers = flattenPartnerServers(props.PartnerServers)

					if props.ReadOnlyEndpoint != nil {
						if pointer.From(props.ReadOnlyEndpoint.FailoverPolicy) == failovergroups.ReadOnlyEndpointFailoverPolicyEnabled {
							state.ReadonlyEndpointFailurePolicyEnabled = true
						}

						if targetServer := pointer.From(props.ReadOnlyEndpoint.TargetServer); targetServer != "" {
							targetServerId, err := commonids.ParseSqlServerIDInsensitively(targetServer)
							if err != nil {
								return err
							}
							state.ReadonlyEndpointTargetServerId = targetServerId.ID()
						}
					}

					state.ReadWriteEndpointFailurePolicy = []ReadWriteEndpointFailurePolicyDataSourceModel{{
						Mode: string(props.ReadWriteEndpoint.FailoverPolicy),
					}}

					state.ReadWriteEndpointFailurePolicy[0].GraceMinutes = pointer.From(props.ReadWriteEndpoint.FailoverWithDataLossGracePeriodMinutes)
				}
			}

			return metadata.Encode(&state)
		},
	}
}

func flattenPartnerServers(input []failovergroups.PartnerInfo) []PartnerServerDataSourceModel {
	output := make([]PartnerServerDataSourceModel, 0)
	if input == nil {
		return output
	}

	for _, partner := range input {
		model := PartnerServerDataSourceModel{
			Location: location.NormalizeNilable(partner.Location),
			Role:     pointer.FromEnum(partner.ReplicationRole),
			ID:       partner.Id,
		}

		output = append(output, model)
	}

	return output
}
