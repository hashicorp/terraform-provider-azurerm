// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cdn_frontdoor_custom_domain_association

import (
	"time"

	"github.com/hashicorp/terraform-provider-azurerm/internal/services/cdn/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages the association between a Front Door (standard/premium) Custom Domain and one or more Front Door (standard/premium) Routes.",
		Create:      resourceCdnFrontDoorCustomDomainAssociationCreate,
		Read:        resourceCdnFrontDoorCustomDomainAssociationRead,
		Update:      resourceCdnFrontDoorCustomDomainAssociationUpdate,
		Delete:      resourceCdnFrontDoorCustomDomainAssociationDelete,

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(4 * time.Hour),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(4 * time.Hour),
			Delete: pluginsdk.DefaultTimeout(6 * time.Hour),
		},

		Importer: pluginsdk.ImporterValidatingResourceIdThen(func(id string) error {
			_, err := parse.FrontDoorCustomDomainAssociationID(id)
			return err
		}, importCdnFrontDoorCustomDomainAssociation()),

		SchemaFunc: pluginsdk.SchemaOnFirstUse(cdnFrontdoorCustomDomainAssociationSchema),
	}
}
