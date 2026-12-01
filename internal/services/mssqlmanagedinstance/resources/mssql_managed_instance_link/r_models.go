// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_managed_instance_link

type MsSqlManagedInstanceLinkModel struct {
	Name                          string   `tfschema:"name"`
	ManagedInstanceId             string   `tfschema:"managed_instance_id"`
	DatabaseNames                 []string `tfschema:"database_names"`
	InstanceAvailabilityGroupName string   `tfschema:"instance_availability_group_name"`
	PartnerAvailabilityGroupName  string   `tfschema:"partner_availability_group_name"`
	PartnerEndpoint               string   `tfschema:"partner_endpoint"`
	FailoverMode                  string   `tfschema:"failover_mode"`
	InstanceLinkRole              string   `tfschema:"instance_link_role"`
	ReplicationMode               string   `tfschema:"replication_mode"`
	SeedingMode                   string   `tfschema:"seeding_mode"`
	PartnerLinkRole               string   `tfschema:"partner_link_role"`
}

func (r Resource) ModelObject() any {
	return &MsSqlManagedInstanceLinkModel{}
}
