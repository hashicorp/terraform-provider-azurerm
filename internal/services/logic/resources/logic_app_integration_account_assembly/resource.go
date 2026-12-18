// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package logic_app_integration_account_assembly

import (
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/logic/2019-05-01/integrationaccountassemblies"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages a Logic App Integration Account Assembly.",
		Create:      resourceLogicAppIntegrationAccountAssemblyCreateUpdate,
		Read:        resourceLogicAppIntegrationAccountAssemblyRead,
		Update:      resourceLogicAppIntegrationAccountAssemblyCreateUpdate,
		Delete:      resourceLogicAppIntegrationAccountAssemblyDelete,

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		Importer: pluginsdk.ImporterValidatingResourceId(func(id string) error {
			_, err := integrationaccountassemblies.ParseAssemblyID(id)
			return err
		}),

		SchemaFunc: pluginsdk.SchemaOnFirstUse(logicAppIntegrationAccountAssemblySchema),
	}
}
