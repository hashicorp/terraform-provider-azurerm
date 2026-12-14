// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package oracle_autonomous_database_clone_from_database

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/oracledatabase/2025-09-01/autonomousdatabases"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/oracle/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

var errRefreshableModelUnsupported = errors.New("remove `refreshable_model` because Oracle Database@Azure does not support refreshable clones")

func (Resource) Arguments() map[string]*pluginsdk.Schema {
	// Clearing a value saved by an older provider must not replace the clone.
	suppressRefreshableModelRemoval := func(_, _, newValue string, _ *pluginsdk.ResourceData) bool {
		return newValue == ""
	}

	args := map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name which should be used for this autonomous database clone from database.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.AutonomousDatabaseName,
		},
		"resource_group_name": commonschema.ResourceGroupName(),

		"location": commonschema.Location(),

		// Clone from database specific required fields

		"source_autonomous_database_id": commonschema.ResourceIDReferenceRequiredForceNew(&autonomousdatabases.AutonomousDatabaseId{}, "source (primary) Autonomous Database"),

		"clone_type": {
			Description:  "The type of clone to create.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringInSlice(autonomousdatabases.PossibleValuesForCloneType(), false),
		},
		"refreshable_model": {
			Description:      "Oracle Database@Azure does not support refreshable clones. Omit this argument.",
			Type:             pluginsdk.TypeString,
			Optional:         true,
			ForceNew:         true,
			DiffSuppressFunc: suppressRefreshableModelRemoval,
			ValidateFunc: func(_ interface{}, _ string) ([]string, []error) {
				return nil, []error{errRefreshableModelUnsupported}
			},
		},

		// Required (inherited from base)

		"admin_password": {
			Description:  "The password for the SYS, SYSTEM, and PDB Admin users. The password must be at least 12 characters long, and contain at least 1 uppercase, 1 lowercase, and 1 numeric character. It cannot contain the double quote symbol (`\"`) or the username `admin`, regardless of casing.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			Sensitive:    true,
			ValidateFunc: validate.AutonomousDatabasePassword,
		},

		"backup_retention_period_in_days": {
			Description:  "Retention period, in days, for backups.",
			Type:         pluginsdk.TypeInt,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.IntBetween(1, 60),
		},

		"character_set": {
			Description:  "The character set for the autonomous database.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"compute_count": {
			Description:  "The compute amount (CPUs) available to the database.",
			Type:         pluginsdk.TypeFloat,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.FloatBetween(2.0, 512.0),
		},

		"compute_model": {
			Description:  "The compute model of the Autonomous Database.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.AdbsComputeModel,
		},

		"data_storage_size_in_tb": {
			Description:  "The maximum storage that can be allocated for the database, in terabytes.",
			Type:         pluginsdk.TypeInt,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.IntBetween(1, 384),
		},

		"database_version": {
			Description:  "A valid Oracle Database version for Autonomous Database.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"database_workload": {
			Description:  "The Autonomous Database workload type.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringInSlice(autonomousdatabases.PossibleValuesForWorkloadType(), false),
		},

		"display_name": {
			Description:  "The user-friendly name for the Autonomous Database.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringLenBetween(1, 255),
		},

		"auto_scaling_enabled": {
			Description: "Whether auto scaling is enabled for the Autonomous Database CPU core count.",
			Type:        pluginsdk.TypeBool,
			Required:    true,
			ForceNew:    true,
		},

		"auto_scaling_for_storage_enabled": {
			Description: "Whether auto scaling is enabled for the Autonomous Database storage.",
			Type:        pluginsdk.TypeBool,
			Required:    true,
			ForceNew:    true,
		},

		"mtls_connection_required": {
			Description: "Whether the Autonomous Database requires mTLS connections.",
			Type:        pluginsdk.TypeBool,
			Required:    true,
			ForceNew:    true,
		},

		"license_model": {
			Description:  "The Oracle license model that applies to the Oracle Autonomous Database.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringInSlice(autonomousdatabases.PossibleValuesForLicenseModel(), false),
		},

		"national_character_set": {
			Description:  "The national character set for the autonomous database.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		// Optional
		"customer_contacts": {
			Description: "A list of customer contacts as email addresses.",
			Type:        pluginsdk.TypeList,
			Optional:    true,
			ForceNew:    true,
			Elem: &pluginsdk.Schema{
				Type:         pluginsdk.TypeString,
				ValidateFunc: validation.IsEmailAddress,
			},
		},
		"allowed_ip_addresses": {
			Description:  "The network access type for the Autonomous Database. If the property is explicitly set to an empty list, it allows secure public access to the database from any IP address. If specific ACL (Access Control List) values are provided, access will be restricted to only the specified IP addresses.",
			Type:         pluginsdk.TypeSet,
			Optional:     true,
			ForceNew:     true,
			MaxItems:     1024,
			ExactlyOneOf: []string{"allowed_ip_addresses", "virtual_network_id"},
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
				ValidateFunc: validation.Any(
					validation.IsIPv4Address,
					validation.IsCIDR,
				),
			},
		},

		"subnet_id": {
			Description:  "The ID of the subnet the resource is associated with.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			RequiredWith: []string{"virtual_network_id"},
		},

		"virtual_network_id": {
			Description:  "The ID of the Virtual Network this Autonomous Database Clone should be created in.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			RequiredWith: []string{"subnet_id"},
			ExactlyOneOf: []string{"allowed_ip_addresses", "virtual_network_id"},
		},

		"tags": commonschema.TagsForceNew(),
	}

	if !features.SixPointOh() {
		args["refreshable_model"] = &pluginsdk.Schema{
			Description:      "Oracle Database@Azure does not support refreshable clones. Omit this argument.",
			Type:             pluginsdk.TypeString,
			Optional:         true,
			ForceNew:         true,
			Deprecated:       "Oracle Database@Azure does not support refreshable clones. Remove this argument before upgrading to v6.0 of the AzureRM Provider.",
			DiffSuppressFunc: suppressRefreshableModelRemoval,
			ValidateFunc:     validation.StringInSlice(autonomousdatabases.PossibleValuesForRefreshableModelType(), false),
		}
	}

	return args
}

func (Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}

func (Resource) CustomizeDiff() sdk.ResourceFunc {
	workloadMatrixForClone := map[string][]string{
		"DW":   {"OLTP", "DW"},
		"OLTP": {"DW", "OLTP"},
		"AJD":  {"OLTP", "DW", "APEX"},
		"APEX": {"AJD", "OLTP", "DW"},
	}
	return sdk.ResourceFunc{
		Timeout: 30 * time.Second,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			if metadata.ResourceDiff == nil {
				return nil
			}

			sourceId := metadata.ResourceDiff.Get("source_autonomous_database_id").(string)
			dbWorkload := metadata.ResourceDiff.Get("database_workload").(string)

			if sourceId == "" || dbWorkload == "" {
				return nil
			}

			if metadata.ResourceDiff.Id() != "" {
				return nil
			}

			sourceWorkload, err := getSourceWorkloadforClone(ctx, sourceId, metadata)
			if err != nil {
				return err
			}

			targets, exists := workloadMatrixForClone[sourceWorkload]
			if !exists {
				return fmt.Errorf("unsupported source workload: %s", sourceWorkload)
			}

			if slices.Contains(targets, dbWorkload) {
				return nil
			}

			return fmt.Errorf("invalid workload: %s->%s not allowed", sourceWorkload, dbWorkload)
		},
	}
}
