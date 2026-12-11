// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_job_private_endpoint

type MsSqlJobPrivateEndpointResourceModel struct {
	Name              string `tfschema:"name"`
	JobAgentId        string `tfschema:"job_agent_id"`
	TargetServerId    string `tfschema:"target_server_id"`
	PrivateEndpointId string `tfschema:"private_endpoint_id"`
}

func (Resource) ModelObject() any {
	return &MsSqlJobPrivateEndpointResourceModel{}
}
