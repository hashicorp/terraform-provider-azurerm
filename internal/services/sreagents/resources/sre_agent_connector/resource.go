// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sre_agent_connector

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerapps/2026-07-01/agentsconnectors"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

//go:generate go run ../../../../tools/generator-tests resourceidentity -properties "name" -compare-values "subscription_id:sre_agent_id,resource_group_name:sre_agent_id,agent_name:sre_agent_id"

type Resource struct{}

var (
	_ sdk.ResourceWithIdentity = Resource{}
	_ sdk.ResourceWithUpdate   = Resource{}
)

func (Resource) ResourceType() string {
	return "azurerm_sre_agent_connector"
}

func (Resource) Description() string {
	return "Manages an SRE Agent Connector."
}

func (Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return agentsconnectors.ValidateConnectorID
}

func (Resource) Identity() resourceids.ResourceId {
	return &agentsconnectors.ConnectorId{}
}
