// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sre_agent_connector

import (
	"regexp"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerapps/2026-07-01/agentsconnectors"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name of the SRE Agent Connector.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringMatch(
				// https://github.com/Azure/azure-rest-api-specs/blob/2848d3070416778357d51f77cfb953318e36d48a/specification/app/resource-manager/Microsoft.App/SreAgent/agentconnector.models.tsp#L29
				regexp.MustCompile(`^[A-Za-z]([-A-Za-z0-9]{0,30}[A-Za-z0-9])$`),
				"must be between 2 and 32 characters, start with a letter, end with a letter or digit, and contain only letters, digits, and hyphens",
			),
		},

		"sre_agent_id": {
			Description:  "The ID of the SRE Agent where the SRE Agent Connector should exist.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: agentsconnectors.ValidateAgentID,
		},

		"data_connector_type": {
			Description:  "The type of data connector, such as `Kusto`.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"data_source": {
			Description:  "The connection string or endpoint of the data source.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			Sensitive:    true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"extended_properties_json": {
			Description: "A JSON-encoded object containing connector-specific properties, including nested objects and arrays.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Sensitive:   true,
			ValidateFunc: validation.All(
				validation.StringIsNotEmpty,
				validation.StringIsJSON,
			),
			DiffSuppressFunc: pluginsdk.SuppressJsonDiff,
		},

		"user_assigned_identity_id": {
			Description:  "The ID of the User Assigned Managed Identity used to access the data source.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: commonids.ValidateUserAssignedIdentityID,
		},
	}
}

func (Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}
