// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package api_management_notification_recipient_user

import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/apimanagement/2023-05-01-preview/notificationrecipientuser"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type Resource struct{}

var _ sdk.Resource = Resource{}

func (r Resource) ResourceType() string {
	return "azurerm_api_management_notification_recipient_user"
}

func (r Resource) Description() string {
	return "Manages an API Management Notification Recipient User."
}

func (r Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return notificationrecipientuser.ValidateRecipientUserID
}
