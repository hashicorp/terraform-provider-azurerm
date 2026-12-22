// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sre_agent_connector

type SREAgentConnectorModel struct {
	Name                   string `tfschema:"name"`
	SREAgentID             string `tfschema:"sre_agent_id"`
	DataConnectorType      string `tfschema:"data_connector_type"`
	DataSource             string `tfschema:"data_source"`
	ExtendedPropertiesJSON string `tfschema:"extended_properties_json"`
	UserAssignedIdentityID string `tfschema:"user_assigned_identity_id"`
}

func (Resource) ModelObject() any {
	return &SREAgentConnectorModel{}
}
