// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package trusted_signing_certificate_profile

import (
	"regexp"

	"github.com/hashicorp/go-azure-sdk/resource-manager/codesigning/2025-10-13/certificateprofiles"
	"github.com/hashicorp/go-azure-sdk/resource-manager/codesigning/2025-10-13/codesigningaccounts"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name of the Trusted Signing Certificate Profile.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			ValidateFunc: validation.All(
				validation.StringLenBetween(5, 100),
				validation.StringMatch(regexp.MustCompile("^[A-Za-z][A-Za-z0-9]*(-[A-Za-z0-9]+)*$"), "must begin with a letter, end with a letter or digit, and contain only alphanumeric characters and non-consecutive hyphens"),
			),
		},

		"identity_validation_id": {
			Description:  "The ID of a completed identity validation in the same subscription as the Trusted Signing Account, used for the certificate subject name.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.IsUUID,
		},

		"profile_type": {
			Description:  "The type of the certificate profile.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringInSlice(certificateprofiles.PossibleValuesForProfileType(), false),
		},

		"trusted_signing_account_id": {
			Description:  "The ID of the Trusted Signing Account in which to create this certificate profile.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: codesigningaccounts.ValidateCodeSigningAccountID,
		},

		"include_city": {
			Description: "Whether to include the city (L) in the certificate subject name.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
			Default:     false,
		},

		"include_country": {
			Description: "Whether to include the country (C) in the certificate subject name.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
			Default:     false,
		},

		"include_postal_code": {
			Description: "Whether to include the postal code (PC) in the certificate subject name.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
			Default:     false,
		},

		"include_state": {
			Description: "Whether to include the state (S) in the certificate subject name.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
			Default:     false,
		},

		"include_street_address": {
			Description: "Whether to include the street address (STREET) in the certificate subject name.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
			Default:     false,
		},
	}
}

func (Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}
