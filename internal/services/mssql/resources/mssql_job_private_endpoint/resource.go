// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_job_private_endpoint

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/jobprivateendpoints"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

//go:generate env GOFILE= go run ../../../../tools/generator-tests resourceidentity -resource-name mssql_job_private_endpoint -service-package-name mssql -properties "name" -compare-values "subscription_id:job_agent_id,resource_group_name:job_agent_id,server_name:job_agent_id,job_agent_name:job_agent_id"

type Resource struct{}

var (
	_ sdk.Resource             = Resource{}
	_ sdk.ResourceWithIdentity = Resource{}
)

func (Resource) Identity() resourceids.ResourceId {
	return &jobprivateendpoints.PrivateEndpointId{}
}

func (Resource) ResourceType() string {
	return "azurerm_mssql_job_private_endpoint"
}

func (Resource) Description() string {
	return "Manages an Elastic Job Private Endpoint."
}

func (Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return jobprivateendpoints.ValidatePrivateEndpointID
}
