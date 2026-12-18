// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_managed_instance_link

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/distributedavailabilitygroups"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name which should be used for this Managed Instance Link.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"managed_instance_id": {
			Description:  "The ID of the Azure SQL Managed Instance on which the Managed Instance Link should exist.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: commonids.ValidateSqlManagedInstanceID,
		},

		"database_names": {
			Description: "A list of database names to replicate in the Managed Instance Link.",
			Type:        pluginsdk.TypeSet,
			Required:    true,
			ForceNew:    true,
			MinItems:    1,
			Elem: &pluginsdk.Schema{
				Type:         pluginsdk.TypeString,
				ValidateFunc: validation.StringIsNotEmpty,
			},
		},

		"instance_availability_group_name": {
			Description:  "The name of the availability group on the Managed Instance side.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"partner_availability_group_name": {
			Description:  "The name of the availability group on the SQL Server side.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"partner_endpoint": {
			Description:  "The SQL Server side database mirroring endpoint URL, such as `TCP://SERVER:7022`.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"failover_mode": {
			Description:  "The link failover mode. `Manual` is intended for two-way failover with a supported SQL Server, `None` for one-way failover to Azure.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			Default:      string(distributedavailabilitygroups.FailoverModeTypeNone),
			ValidateFunc: validation.StringInSlice(distributedavailabilitygroups.PossibleValuesForFailoverModeType(), false),
		},

		"instance_link_role": {
			Description:  "The link role of the Managed Instance side.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			Default:      string(distributedavailabilitygroups.LinkRoleSecondary),
			ValidateFunc: validation.StringInSlice(distributedavailabilitygroups.PossibleValuesForLinkRole(), false),
		},

		"replication_mode": {
			Description:  "The replication mode of the link.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Default:      string(distributedavailabilitygroups.ReplicationModeTypeAsync),
			ValidateFunc: validation.StringInSlice(distributedavailabilitygroups.PossibleValuesForReplicationModeType(), false),
		},

		"seeding_mode": {
			Description:  "The database seeding mode.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			Default:      string(distributedavailabilitygroups.SeedingModeTypeAutomatic),
			ValidateFunc: validation.StringInSlice(distributedavailabilitygroups.PossibleValuesForSeedingModeType(), false),
		},
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"partner_link_role": {
			Description: "The link role of the SQL Server side.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}
