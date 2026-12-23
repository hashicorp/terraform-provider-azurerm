// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package app_service_managed_certificate

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/web/2023-12-01/webapps"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func appServiceManagedCertificateSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"custom_hostname_binding_id": {
			Description:  "The ID of the App Service Custom Hostname Binding for the Certificate.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: webapps.ValidateHostNameBindingID,
		},

		"canonical_name": {
			Description: "The Canonical Name of the Certificate.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"friendly_name": {
			Description: "The friendly name of the Certificate.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"subject_name": {
			Description: "The Subject Name for the Certificate.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"host_names": {
			Description: "The list of Host Names for the Certificate.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"issuer": {
			Description: "The issuer of the Certificate.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"issue_date": {
			Description: "The Start date for the Certificate.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"expiration_date": {
			Description: "The expiration date of the Certificate.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"thumbprint": {
			Description: "The Certificate Thumbprint.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"tags": commonschema.Tags(),
	}
}
