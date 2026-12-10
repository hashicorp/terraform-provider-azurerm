// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package api_management_authorization_server

import (
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/apimanagement/2022-08-01/authorizationserver"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages an Authorization Server within an API Management Service.",
		Create:      resourceApiManagementAuthorizationServerCreateUpdate,
		Read:        resourceApiManagementAuthorizationServerRead,
		Update:      resourceApiManagementAuthorizationServerCreateUpdate,
		Delete:      resourceApiManagementAuthorizationServerDelete,
		Importer: pluginsdk.ImporterValidatingResourceId(func(id string) error {
			_, err := authorizationserver.ParseAuthorizationServerID(id)
			return err
		}),

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(apiManagementAuthorizationServerSchema),
	}
}
