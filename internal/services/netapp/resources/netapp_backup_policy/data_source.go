// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package netapp_backup_policy

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/netapp/2026-05-01/backuppolicies"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	netappclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/netapp/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/netapp/models"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

func (r DataSource) ResourceType() string {
	return "azurerm_netapp_backup_policy"
}

func (r DataSource) Description() string {
	return "Use this data source to access information about an existing NetApp Backup Vault."
}

func (r DataSource) ModelObject() any {
	return &models.NetAppBackupVaultModel{}
}

func (r DataSource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return backuppolicies.ValidateBackupPolicyID
}

func (r DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name of the NetApp Backup Policy.",
			Type:        pluginsdk.TypeString,
			Required:    true,
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"account_name": {
			Description: "The name of the NetApp Account in which the NetApp Policy exists.",
			Type:        pluginsdk.TypeString,
			Required:    true,
		},
	}
}

func (r DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"location": commonschema.LocationComputed(),

		"tags": commonschema.TagsDataSource(),

		"daily_backups_to_keep": {
			Description: "The number of daily backups to keep.",
			Type:        pluginsdk.TypeInt,
			Computed:    true,
		},

		"weekly_backups_to_keep": {
			Description: "The number of weekly backups to keep.",
			Type:        pluginsdk.TypeInt,
			Computed:    true,
		},

		"monthly_backups_to_keep": {
			Description: "The number of monthly backups to keep.",
			Type:        pluginsdk.TypeInt,
			Computed:    true,
		},

		"enabled": {
			Description: "Whether the Backup Policy is enabled.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},
	}
}

func (r DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := netappclient.From(metadata.Client).BackupPolicyClient

			var state models.NetAppBackupPolicyModel
			if err := metadata.Decode(&state); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			backupPolicyID := backuppolicies.NewBackupPolicyID(account.From(metadata.Client).SubscriptionId, state.ResourceGroupName, state.AccountName, state.Name)

			existing, err := client.Get(ctx, backupPolicyID)
			if err != nil {
				if response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("%s was not found", backupPolicyID)
				}
				return fmt.Errorf("retrieving %s: %+v", backupPolicyID, err)
			}

			if model := existing.Model; model != nil {
				state.Location = location.Normalize(model.Location)
				state.Tags = pointer.From(model.Tags)
				state.DailyBackupsToKeep = pointer.From(model.Properties.DailyBackupsToKeep)
				state.WeeklyBackupsToKeep = pointer.From(model.Properties.WeeklyBackupsToKeep)
				state.MonthlyBackupsToKeep = pointer.From(model.Properties.MonthlyBackupsToKeep)
				state.Enabled = pointer.From(model.Properties.Enabled)
			}

			metadata.SetID(backupPolicyID)

			return metadata.Encode(&state)
		},
	}
}
