// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_managed_instance_server_trust_group

type MsSqlManagedInstanceServerTrustGroupModel struct {
	Name               string   `tfschema:"name"`
	ResourceGroupName  string   `tfschema:"resource_group_name"`
	Location           string   `tfschema:"location"`
	ManagedInstanceIds []string `tfschema:"managed_instance_ids"`
	TrustScopes        []string `tfschema:"trust_scopes"`
}

func (Resource) ModelObject() any {
	return &MsSqlManagedInstanceServerTrustGroupModel{}
}
