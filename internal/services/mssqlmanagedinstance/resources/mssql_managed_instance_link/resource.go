// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mssql_managed_instance_link

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/distributedavailabilitygroups"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

//go:generate env GOFILE= go run ../../../../tools/generator-tests resourceidentity -resource-name mssql_managed_instance_link -service-package-name mssqlmanagedinstance -properties "name" -compare-values "subscription_id:managed_instance_id,resource_group_name:managed_instance_id,managed_instance_name:managed_instance_id" -test-env-vars "ARM_TEST_MSSQL_MI_LINK_MANAGED_INSTANCE_ID,ARM_TEST_MSSQL_MI_LINK_PARTNER_ENDPOINT,ARM_TEST_MSSQL_MI_LINK_PARTNER_AVAILABILITY_GROUP_NAME,ARM_TEST_MSSQL_MI_LINK_DATABASE_NAME" -test-sequential

var (
	_ sdk.ResourceWithUpdate   = Resource{}
	_ sdk.ResourceWithIdentity = Resource{}
)

type Resource struct{}

func (r Resource) ResourceType() string {
	return "azurerm_mssql_managed_instance_link"
}

func (r Resource) Description() string {
	return "Manages a Managed Instance Link (Distributed Availability Group) between a SQL Server and an Azure SQL Managed Instance."
}

func (r Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return distributedavailabilitygroups.ValidateDistributedAvailabilityGroupID
}

func (r Resource) Identity() resourceids.ResourceId {
	return &distributedavailabilitygroups.DistributedAvailabilityGroupId{}
}
