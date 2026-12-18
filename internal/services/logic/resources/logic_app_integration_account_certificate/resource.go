// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package logic_app_integration_account_certificate

import (
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/logic/2019-05-01/integrationaccountcertificates"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages a Logic App Integration Account Certificate.",
		Create:      resourceLogicAppIntegrationAccountCertificateCreateUpdate,
		Read:        resourceLogicAppIntegrationAccountCertificateRead,
		Update:      resourceLogicAppIntegrationAccountCertificateCreateUpdate,
		Delete:      resourceLogicAppIntegrationAccountCertificateDelete,

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		Importer: pluginsdk.ImporterValidatingResourceId(func(id string) error {
			_, err := integrationaccountcertificates.ParseCertificateID(id)
			return err
		}),

		SchemaFunc: pluginsdk.SchemaOnFirstUse(logicAppIntegrationAccountCertificateSchema),
	}
}
