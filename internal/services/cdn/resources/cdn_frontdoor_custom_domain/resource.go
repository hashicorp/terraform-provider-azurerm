// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cdn_frontdoor_custom_domain

import (
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/afddomains"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages a Front Door (standard/premium) Custom Domain.",
		Create:      resourceCdnFrontDoorCustomDomainCreate,
		Read:        resourceCdnFrontDoorCustomDomainRead,
		Update:      resourceCdnFrontDoorCustomDomainUpdate,
		Delete:      resourceCdnFrontDoorCustomDomainDelete,

		Timeouts: &pluginsdk.ResourceTimeout{
			// NOTE: These timeouts are extremely long due to the manual
			// step of approving the private link if defined.
			Create: pluginsdk.DefaultTimeout(12 * time.Hour),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(24 * time.Hour),
			Delete: pluginsdk.DefaultTimeout(12 * time.Hour),
		},

		Importer: pluginsdk.ImporterValidatingResourceId(func(id string) error {
			_, err := afddomains.ParseCustomDomainID(id)
			return err
		}),

		CustomizeDiff: pluginsdk.CustomDiffWithAll(
			pluginsdk.CustomizeDiffShim(frontDoorCustomDomainHostNameCustomizeDiff),
			pluginsdk.CustomizeDiffShim(frontDoorCustomDomainTlsCustomizeDiff),
		),

		SchemaFunc: pluginsdk.SchemaOnFirstUse(cdnFrontdoorCustomDomainSchema),
	}
}
