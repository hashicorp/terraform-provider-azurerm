// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_managed_instance_server_trust_group

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/servertrustgroups"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

//go:generate go run ../../../../tools/generator-tests resourceidentity -properties "name,resource_group_name,location_name:location"

type Resource struct{}

var (
	_ sdk.Resource             = Resource{}
	_ sdk.ResourceWithUpdate   = Resource{}
	_ sdk.ResourceWithIdentity = Resource{}
)

func (Resource) ResourceType() string {
	return "azurerm_mssql_managed_instance_server_trust_group"
}

func (Resource) Description() string {
	return "Manages an Azure SQL Managed Instance Server Trust Group."
}

func (Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return servertrustgroups.ValidateServerTrustGroupID
}

func (Resource) Identity() resourceids.ResourceId {
	return &servertrustgroups.ServerTrustGroupId{}
}
