// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package new_relic_monitor

import (
	"regexp"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/newrelic/2026-06-01/newrelicmonitorresources"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/suppress"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name which should be used for this Azure Native New Relic Monitor.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringMatch(
				regexp.MustCompile(`^[\w\-]{1,32}$`),
				`name must be between 1 and 32 characters in length and may contain only letters, numbers, hyphens and underscores`,
			),
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"location": commonschema.Location(),

		"plan": {
			Type:     pluginsdk.TypeList,
			Required: true,
			ForceNew: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"effective_date": {
						Description:      "The date when plan was applied.",
						Type:             pluginsdk.TypeString,
						Required:         true,
						ForceNew:         true,
						ValidateFunc:     validation.IsRFC3339Time,
						DiffSuppressFunc: suppress.RFC3339Time,
					},

					// Enum is removed https://github.com/Azure/azure-rest-api-specs/issues/31093
					"billing_cycle": {
						Description: "The billing cycles.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						ForceNew:    true,
						Default:     "MONTHLY",
						ValidateFunc: validation.StringInSlice([]string{
							"MONTHLY",
							"WEEKLY",
							"YEARLY",
						}, false),
					},

					"plan_id": {
						Description: "The plan ID published by NewRelic.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						ForceNew:    true,
						Default:     "newrelic-pay-as-you-go-free-live",
						ValidateFunc: validation.StringInSlice([]string{
							"newrelic-pay-as-you-go-free-live",
						}, false),
					},

					"usage_type": {
						Description:  "The usage type.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ForceNew:     true,
						Default:      string(newrelicmonitorresources.UsageTypePAYG),
						ValidateFunc: validation.StringInSlice(newrelicmonitorresources.PossibleValuesForUsageType(), false),
					},
				},
			},
		},

		"user": {
			Type:     pluginsdk.TypeList,
			Required: true,
			ForceNew: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"email": {
						Description:  "The user Email.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ForceNew:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"first_name": {
						Description:  "The first name.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ForceNew:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"last_name": {
						Description:  "The last name.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ForceNew:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"phone_number": {
						Description:  "The contact phone number.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ForceNew:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
				},
			},
		},

		"account_creation_source": {
			Description:  "The source of account creation.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			Default:      string(newrelicmonitorresources.AccountCreationSourceLIFTR),
			ValidateFunc: validation.StringInSlice(newrelicmonitorresources.PossibleValuesForAccountCreationSource(), false),
		},

		"account_id": {
			Description:  "The account ID.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Computed:     true, // azignore:AZS007 - pre-existing violation
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"identity": commonschema.SystemAssignedIdentityOptionalForceNew(),

		"ingestion_key": {
			Description:  "The ingestion key of account.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			Sensitive:    true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"organization_id": {
			Description:  "The organization ID.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Computed:     true, // azignore:AZS007 - pre-existing violation
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"org_creation_source": {
			Description:  "The source of org creation.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			Default:      string(newrelicmonitorresources.OrgCreationSourceLIFTR),
			ValidateFunc: validation.StringInSlice(newrelicmonitorresources.PossibleValuesForOrgCreationSource(), false),
		},

		"user_id": {
			Description:  "The user ID.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}
