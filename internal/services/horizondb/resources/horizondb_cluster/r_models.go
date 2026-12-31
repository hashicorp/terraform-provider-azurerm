// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package horizondb_cluster

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
)

type HorizondbClusterResourceModel struct {
	Name                           string                               `tfschema:"name"`
	ResourceGroupName              string                               `tfschema:"resource_group_name"`
	Location                       string                               `tfschema:"location"`
	PostgresqlVersion              string                               `tfschema:"postgresql_version"`
	ReadWritePool                  []HorizondbClusterPool               `tfschema:"read_write_pool"`
	AdministratorLogin             string                               `tfschema:"administrator_login"`
	AdministratorPassword          string                               `tfschema:"administrator_password"`
	AdministratorPasswordWOVersion int64                                `tfschema:"administrator_password_wo_version"`
	BackupRetentionInDays          int64                                `tfschema:"backup_retention_in_days"`
	CustomerManagedKey             []HorizondbClusterCustomerManagedKey `tfschema:"customer_managed_key"`
	GeoRedundantBackupEnabled      bool                                 `tfschema:"geo_redundant_backup_enabled"`
	Identity                       []identity.ModelUserAssigned         `tfschema:"identity"`
	PublicNetworkAccess            string                               `tfschema:"public_network_access"`
	PointInTimeRestore             []HorizondbClusterPointInTimeRestore `tfschema:"point_in_time_restore"`
	Tags                           map[string]string                    `tfschema:"tags"`
}

type HorizondbClusterCustomerManagedKey struct {
	KeyVaultKeyId          string `tfschema:"key_vault_key_id"`
	UserAssignedIdentityId string `tfschema:"user_assigned_identity_id"`
}

func (Resource) ModelObject() any {
	return &HorizondbClusterResourceModel{}
}
