// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package horizondb_cluster

import (
	"context"
	"regexp"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/keyvault"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/horizondb/2026-10-01-preview/clusters"
	"github.com/hashicorp/go-azure-sdk/resource-manager/horizondb/2026-10-01-preview/pools"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name of the HorizonDB Cluster.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			ValidateFunc: validation.All(
				validation.StringLenBetween(1, 63),
				validation.StringMatch(regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`), "must contain only lowercase letters, numbers and hyphens and start and end with a letter or number"),
			),
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"location": commonschema.Location(),

		"administrator_login": {
			Description:  "The PostgreSQL administrator login name.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringLenBetween(1, 63),
		},

		"read_write_pool": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MinItems: 1,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "The name of the Pool.",
						Type:        pluginsdk.TypeString,
						Required:    true,
						ForceNew:    true,
						ValidateFunc: validation.All(
							validation.StringLenBetween(1, 63),
							validation.StringMatch(regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`), "must contain only lowercase letters, numbers and hyphens and start and end with a letter or number"),
						),
					},

					"compute": {
						Type:     pluginsdk.TypeList,
						Required: true,
						MinItems: 1,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"processor": {
									Description:  "The processor type.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(pools.PossibleValuesForComputeProcessorType(), false),
								},

								"generation": {
									Description:  "The compute generation.",
									Type:         pluginsdk.TypeInt,
									Required:     true,
									ValidateFunc: validation.IntInSlice([]int{1}),
								},

								"vcores": {
									Description:  "The provisioned compute capacity in vCores.",
									Type:         pluginsdk.TypeInt,
									Required:     true,
									ValidateFunc: validation.IntInSlice([]int{2, 4, 8, 16, 20, 32, 48, 64, 96}),
								},
							},
						},
					},
					"node_count": {
						Description:  "The number of nodes allocated to the Pool.",
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IntBetween(1, 16),
					},

					"high_availability_mode": {
						Description:  "The high-availability mode.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(pools.PossibleValuesForPoolHighAvailabilityMode(), false),
					},

					"id": {
						Description: "The ID of the HorizonDB Pool.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"administrator_password": {
			Description:   "The PostgreSQL administrator password.",
			Type:          pluginsdk.TypeString,
			Optional:      true,
			Sensitive:     true,
			ValidateFunc:  validation.StringLenBetween(8, 128),
			ConflictsWith: []string{"administrator_password_wo"},
			AtLeastOneOf:  []string{"administrator_password", "administrator_password_wo"},
		},

		"administrator_password_wo": {
			Description:   "The PostgreSQL administrator password.",
			Type:          pluginsdk.TypeString,
			Optional:      true,
			WriteOnly:     true,
			ValidateFunc:  validation.StringLenBetween(8, 128),
			RequiredWith:  []string{"administrator_password_wo_version"},
			ConflictsWith: []string{"administrator_password"},
			AtLeastOneOf:  []string{"administrator_password", "administrator_password_wo"},
		},

		"administrator_password_wo_version": {
			Description:  "A positive integer used to trigger an update for `administrator_password_wo`. Increment this value when updating the write-only password.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			ValidateFunc: validation.IntAtLeast(1),
			RequiredWith: []string{"administrator_password_wo"},
		},

		"backup_retention_in_days": {
			Description:  "The backup retention period in days.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			Default:      7,
			ValidateFunc: validation.IntBetween(1, 35),
		},

		"customer_managed_key": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			ForceNew: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"key_vault_key_id": {
						Type:     pluginsdk.TypeString,
						Required: true,
						ValidateFunc: validation.All(
							keyvault.ValidateNestedItemID(keyvault.VersionTypeVersionless, keyvault.NestedItemTypeKey),
							validation.StringMatch(
								regexp.MustCompile(`^https://[A-Za-z0-9.-]+/keys/[A-Za-z0-9-]{1,127}$`),
								"must be a versionless HTTPS Key Vault key URI without a trailing slash",
							),
						),
					},

					"user_assigned_identity_id": commonschema.ResourceIDReferenceRequired(&commonids.UserAssignedIdentityId{}, "User Assigned Identity"),
				},
			},
		},

		"geo_redundant_backup_enabled": {
			Description: "Whether `geo redundant backup` is enabled.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
			Default:     false,
		},

		"identity": commonschema.UserAssignedIdentityOptional(),

		"point_in_time_restore": {
			Type:         pluginsdk.TypeList,
			Optional:     true,
			ForceNew:     true,
			MaxItems:     1,
			ExactlyOneOf: []string{"postgresql_version", "point_in_time_restore"},
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"point_in_time_utc": {
						Description:  "The restore timestamp in RFC3339 format.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ForceNew:     true,
						ValidateFunc: validation.IsRFC3339Time,
					},

					"source_horizondb_cluster_id": commonschema.ResourceIDReferenceRequiredForceNew(&clusters.ClusterId{}, "source HorizonDB Cluster"),

					"source_location": {
						Description:  "The Azure Region of the source HorizonDB Cluster.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ForceNew:     true,
						ValidateFunc: validation.StringIsNotEmpty,
						StateFunc:    location.StateFunc,
					},
				},
			},
		},

		"postgresql_version": {
			Description: "The PostgreSQL major version.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			// NOTE: O+C - Restored clusters inherit their PostgreSQL version from the source backup.
			Computed:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringInSlice(clusters.PossibleValuesForPostgreSqlVersion(), false),
			ExactlyOneOf: []string{"postgresql_version", "point_in_time_restore"},
		},

		"public_network_access": {
			Description:  "The public network access setting for the HorizonDB Cluster.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Default:      string(clusters.PublicNetworkAccessStateDisabled),
			ValidateFunc: validation.StringInSlice(clusters.PossibleValuesForPublicNetworkAccessState(), false),
		},

		"tags": commonschema.Tags(),
	}
}

func (Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}

func (Resource) CustomizeDiff() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			diff := metadata.ResourceDiff
			config := diff.GetRawConfig()
			if err := validateHorizondbClusterPoolConfig(config); err != nil {
				return err
			}
			return validateHorizondbClusterCustomerManagedKey(diff)
		},
	}
}
