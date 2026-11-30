// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package app_service_certificate_order

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func appServiceCertificateOrderSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "Specifies the name of the certificate.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"location": commonschema.Location(),

		"resource_group_name": commonschema.ResourceGroupName(),

		"auto_renew": {
			Description: "true if the certificate should be automatically renewed when it expires; otherwise, false.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     true,
		},

		"certificates": {
			Description: "State of the Key Vault secret.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"certificate_name": {
						Description: "The name of the App Service Certificate.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"key_vault_id": {
						Description: "Key Vault resource Id.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"key_vault_secret_name": {
						Description: "Key Vault secret name.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"provisioning_state": {
						Description: "Status of the Key Vault secret.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"csr": {
			Description:   "Last CSR that was created for this order.",
			Type:          pluginsdk.TypeString,
			Optional:      true,
			Computed:      true, // azignore:AZS007 - pre-existing violation
			ConflictsWith: []string{"distinguished_name"},
		},

		"distinguished_name": {
			Description:   "The Distinguished Name for the App Service Certificate Order.",
			Type:          pluginsdk.TypeString,
			Optional:      true,
			Computed:      true, // azignore:AZS007 - pre-existing violation
			ConflictsWith: []string{"csr"},
		},

		"key_size": {
			Description:  "Certificate key size.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			Default:      2048,
			ValidateFunc: validation.IntAtLeast(0),
		},

		"product_type": {
			Description: "Certificate product type, such as `Standard` or `WildCard`.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Default:     "Standard",
			ValidateFunc: validation.StringInSlice([]string{
				"Standard",
				"WildCard",
			}, false),
		},

		"validity_in_years": {
			Description:  "Duration in years (must be between `1` and `3`).",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			Default:      1,
			ValidateFunc: validation.IntBetween(1, 3),
		},

		"domain_verification_token": {
			Description: "Domain verification token.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"status": {
			Description: "Current order status.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"expiration_time": {
			Description: "Certificate expiration time.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"is_private_key_external": {
			Description: "Whether the private key is external or not.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},

		"app_service_certificate_not_renewable_reasons": {
			Description: "Reasons why App Service Certificate is not renewable at the current moment.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"signed_certificate_thumbprint": {
			Description: "Certificate thumbprint for signed certificate.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"root_thumbprint": {
			Description: "Certificate thumbprint for root certificate.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"intermediate_thumbprint": {
			Description: "Certificate thumbprint intermediate certificate.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"tags": commonschema.Tags(),
	}
}
