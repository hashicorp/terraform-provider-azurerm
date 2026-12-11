// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package security_center_assessment

import (
	"time"

	"github.com/hashicorp/terraform-provider-azurerm/internal/services/securitycenter/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages the Security Center Assessment for Azure Security Center.",
		Create:      resourceSecurityCenterAssessmentCreateUpdate,
		Read:        resourceSecurityCenterAssessmentRead,
		Update:      resourceSecurityCenterAssessmentCreateUpdate,
		Delete:      resourceSecurityCenterAssessmentDelete,

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		Importer: pluginsdk.ImporterValidatingResourceId(func(id string) error {
			_, err := parse.AssessmentID(id)
			return err
		}),

		SchemaFunc: pluginsdk.SchemaOnFirstUse(securityCenterAssessmentSchema),
	}
}
