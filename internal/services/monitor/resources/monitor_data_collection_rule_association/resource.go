// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package monitor_data_collection_rule_association

//go:generate go run ../../../../tools/generator-tests resourceidentity -properties "resource_uri:target_resource_id,name"

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/insights/2023-03-11/datacollectionruleassociations"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type Resource struct{}

var (
	_ sdk.ResourceWithIdentity = Resource{}
	_ sdk.ResourceWithUpdate   = Resource{}
)

func (r Resource) Identity() resourceids.ResourceId {
	return &datacollectionruleassociations.ScopedDataCollectionRuleAssociationId{}
}

func (r Resource) ResourceType() string {
	return "azurerm_monitor_data_collection_rule_association"
}

func (r Resource) Description() string {
	return "Manages a Data Collection Rule Association."
}

func (r Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return datacollectionruleassociations.ValidateScopedDataCollectionRuleAssociationID
}
