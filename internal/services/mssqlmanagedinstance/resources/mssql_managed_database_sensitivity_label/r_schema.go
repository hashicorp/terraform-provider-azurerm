// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_managed_database_sensitivity_label

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/manageddatabasesensitivitylabels"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"column_name": {
			Description:  "The name of the column to classify.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringLenBetween(1, 128),
		},

		"managed_database_id": {
			Description:  "The ID of the MSSQL Managed Database containing the column.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: commonids.ValidateSqlManagedInstanceDatabaseID,
		},

		"schema_name": {
			Description:  "The name of the schema containing the table.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringLenBetween(1, 128),
		},

		"table_name": {
			Description:  "The name of the table containing the column.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringLenBetween(1, 128),
		},

		"information_type": {
			Description:  "The type of information stored in the column.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringLenBetween(1, 128),
			AtLeastOneOf: []string{"information_type", "label_name"},
		},

		"information_type_id": {
			Description:  "The UUID of the information type.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.IsUUID,
		},

		"label_id": {
			Description:  "The UUID of the sensitivity label.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.IsUUID,
		},

		"label_name": {
			Description:  "The name of the sensitivity label assigned to the column.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringLenBetween(1, 128),
			AtLeastOneOf: []string{"information_type", "label_name"},
		},

		"rank": {
			Description: "The sensitivity rank of the column.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			ValidateFunc: validation.StringInSlice([]string{
				// Note: Whilst the `None` value exists it's handled in the Create/Update and Read functions.
				string(manageddatabasesensitivitylabels.SensitivityLabelRankCritical),
				string(manageddatabasesensitivitylabels.SensitivityLabelRankHigh),
				string(manageddatabasesensitivitylabels.SensitivityLabelRankLow),
				string(manageddatabasesensitivitylabels.SensitivityLabelRankMedium),
			}, false),
		},
	}
}

func (Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}
