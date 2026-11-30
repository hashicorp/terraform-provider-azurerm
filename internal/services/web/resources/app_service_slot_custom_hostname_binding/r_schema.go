// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package app_service_slot_custom_hostname_binding

import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/web/2023-12-01/webapps"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func appServiceSlotCustomHostnameBindingSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"app_service_slot_id": {
			Description:  "The ID of the App Service Slot.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: webapps.ValidateSlotID,
		},

		"hostname": {
			Description: "Specifies the Custom Hostname to use for the App Service, example `www.example.com`.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
		},

		"ssl_state": {
			Description: "The SSL type.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Computed:    true, // azignore:AZS007 - pre-existing violation
			ForceNew:    true,
			ValidateFunc: validation.StringInSlice([]string{
				string(webapps.SslStateIPBasedEnabled),
				string(webapps.SslStateSniEnabled),
			}, false),
		},

		"thumbprint": {
			Description:  "The SSL certificate thumbprint.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Computed:     true, // azignore:AZS007 - pre-existing violation
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"virtual_ip": {
			Description: "The virtual IP address assigned to the hostname if IP based SSL is enabled.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}
