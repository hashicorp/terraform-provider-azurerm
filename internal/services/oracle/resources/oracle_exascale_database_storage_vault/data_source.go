// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package oracle_exascale_database_storage_vault

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/zones"
	"github.com/hashicorp/go-azure-sdk/resource-manager/oracledatabase/2025-09-01/exascaledbstoragevaults"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	oracleclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/oracle/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/oracle/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

type ExascaleDatabaseStorageVaultDataModel struct {
	Location          string       `tfschema:"location"`
	Name              string       `tfschema:"name"`
	ResourceGroupName string       `tfschema:"resource_group_name"`
	Zones             zones.Schema `tfschema:"zones"`

	AdditionalFlashCachePercentage int64                                 `tfschema:"additional_flash_cache_percentage"`
	AttachedShapeAttributes        []string                              `tfschema:"attached_shape_attributes"`
	Description                    string                                `tfschema:"description"`
	DisplayName                    string                                `tfschema:"display_name"`
	ExadataInfrastructureId        string                                `tfschema:"exadata_infrastructure_id"`
	HighCapacityDatabaseStorage    []ExascaleDatabaseStorageDetailsModel `tfschema:"high_capacity_database_storage"`
	LifecycleDetails               string                                `tfschema:"lifecycle_details"`
	LifecycleState                 string                                `tfschema:"lifecycle_state"`
	Ocid                           string                                `tfschema:"ocid"`
	OciUrl                         string                                `tfschema:"oci_url"`
	TimeZone                       string                                `tfschema:"time_zone"`
	VirtualMachineClusterCount     int64                                 `tfschema:"virtual_machine_cluster_count"`
}

func (d DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

		"name": {
			Description: "The name of this Exadata Database Storage Vault.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ValidateFunc: validation.All(
				validation.StringLenBetween(1, 255),
				validate.ExascaleDatabaseStorageVaultName,
			),
		},
	}
}

func (d DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"location": commonschema.LocationComputed(),

		"additional_flash_cache_percentage": {
			Description: "The size of additional Flash Cache in percentage of High Capacity database storage.",
			Type:        pluginsdk.TypeInt,
			Computed:    true,
		},

		"attached_shape_attributes": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"description": {
			Description: "Exadata Database Storage Vault description.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"display_name": {
			Description: "The user-friendly name for the Exadata Database Storage Vault.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"exadata_infrastructure_id": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"high_capacity_database_storage": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"available_size_in_gb": {
						Description: "Available capacity in gigabytes.",
						Type:        pluginsdk.TypeInt,
						Computed:    true,
					},
					"total_size_in_gb": {
						Description: "Total capacity in gigabytes.",
						Type:        pluginsdk.TypeInt,
						Computed:    true,
					},
				},
			},
		},

		"time_zone": {
			Description: "The time zone of the Exadata Database Storage Vault.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"lifecycle_state": {
			Description: "Exadata Database Storage Vault lifecycle state enum.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"lifecycle_details": {
			Description: "Additional information about the current lifecycle state.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"virtual_machine_cluster_count": {
			Description: "The number of Exadata Virtual Machine clusters used the Exadata Database Storage Vault.",
			Type:        pluginsdk.TypeInt,
			Computed:    true,
		},

		"ocid": {
			Description: "The [OCID](https://docs.oracle.com/en-us/iaas/Content/General/Concepts/identifiers.htm) of the Exadata Database Storage Vault.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"oci_url": {
			Description: "The URL of the resource in the OCI console.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"zones": commonschema.ZonesMultipleComputed(),
	}
}

func (d DataSource) ModelObject() any {
	return &ExascaleDatabaseStorageVaultDataModel{}
}

func (d DataSource) ResourceType() string {
	return "azurerm_oracle_exascale_database_storage_vault"
}

func (d DataSource) Description() string {
	return "Use this data source to access information about an existing Exadata Database Storage Vault."
}

func (d DataSource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return exascaledbstoragevaults.ValidateExascaleDbStorageVaultID
}

func (d DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := oracleclient.From(metadata.Client).OracleClient.ExascaleDbStorageVaults
			subscriptionId := account.From(metadata.Client).SubscriptionId

			var state ExascaleDatabaseStorageVaultDataModel
			if err := metadata.Decode(&state); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			id := exascaledbstoragevaults.NewExascaleDbStorageVaultID(subscriptionId, state.ResourceGroupName, state.Name)

			resp, err := client.Get(ctx, id)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return fmt.Errorf("%s was not found", id)
				}
				return err
			}

			if model := resp.Model; model != nil {
				state.Location = location.Normalize(model.Location)
				state.Zones = pointer.From(model.Zones)
				if props := model.Properties; props != nil {
					state.AdditionalFlashCachePercentage = pointer.From(props.AdditionalFlashCacheInPercent)
					state.AttachedShapeAttributes = FlattenAttachedShapeAttribute(props.AttachedShapeAttributes)
					state.DisplayName = props.DisplayName
					state.Description = pointer.From(props.Description)
					state.ExadataInfrastructureId = pointer.From(props.ExadataInfrastructureId)
					state.HighCapacityDatabaseStorage = FlattenHighCapacityDatabaseStorage(props.HighCapacityDatabaseStorage)
					state.TimeZone = pointer.From(props.TimeZone)
					state.LifecycleState = pointer.FromEnum(props.LifecycleState)
					state.LifecycleDetails = pointer.From(props.LifecycleDetails)
					state.VirtualMachineClusterCount = pointer.From(props.VMClusterCount)
					state.Ocid = pointer.From(props.Ocid)
					state.OciUrl = pointer.From(props.OciURL)
				}
			}

			metadata.SetID(id)

			return metadata.Encode(&state)
		},
	}
}
