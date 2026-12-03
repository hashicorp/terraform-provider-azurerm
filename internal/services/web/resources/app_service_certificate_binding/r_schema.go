// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package app_service_certificate_binding

import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/web/2023-12-01/certificates"
	"github.com/hashicorp/go-azure-sdk/resource-manager/web/2023-12-01/webapps"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func appServiceCertificateBindingSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"hostname_binding_id": {
			Description:  "The ID of the Custom Domain/Hostname Binding.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: webapps.ValidateHostNameBindingID,
		},

		"certificate_id": {
			Description:  "The ID of the certificate to bind to the custom domain.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: certificates.ValidateCertificateID,
		},

		"ssl_state": {
			Description: "The type of certificate binding.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringInSlice([]string{
				string(webapps.SslStateIPBasedEnabled),
				string(webapps.SslStateSniEnabled),
			}, false),
		},

		"hostname": {
			Description: "The hostname of the bound certificate.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"app_service_name": {
			Description: "The name of the App Service to which the certificate was bound.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"thumbprint": {
			Description: "The certificate thumbprint.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}
