// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package subscription

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/subscription/2021-10-01/subscriptions"
	billingValidate "github.com/hashicorp/terraform-provider-azurerm/internal/services/billing/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/subscription/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func subscriptionSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"subscription_name": {
			Description:  "The name of the Subscription. This is the Display Name in the portal.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validate.SubscriptionName,
		},

		"alias": {
			Description: "The Alias name for the subscription. Terraform will generate a new GUID if this is not supplied.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			// Note: O+C - This value is supplied by the provider if omitted so must remain `Computed`
			Computed:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"billing_scope_id": {
			Description: "The Azure Billing Scope ID. Can be a Microsoft Customer Account Billing Scope ID, a Microsoft Partner Account Billing Scope ID or an Enrollment Billing Scope ID.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			ValidateFunc: validation.Any(
				billingValidate.MicrosoftCustomerAccountBillingScopeID,
				billingValidate.EnrollmentBillingScopeID,
				billingValidate.MicrosoftPartnerAccountBillingScopeID,
			),
			ExactlyOneOf: []string{
				"subscription_id",
				"billing_scope_id",
			},
		},

		"workload": {
			Description: "The workload type of the Subscription.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			ForceNew:    true,
			// Other RP's have updated Constants with contextual prefixes so these are likely to change
			ValidateFunc: validation.StringInSlice(subscriptions.PossibleValuesForWorkload(), false),
			// Workload is not exposed in any way, so must be ignored if the resource is imported.
			DiffSuppressFunc: func(k, old, new string, d *pluginsdk.ResourceData) bool {
				return new == ""
			},
		},

		"subscription_id": {
			Description: "The ID of the Subscription.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			// Note: O+C because Azure returns a computed value when a new subscription is created
			Computed:     true,
			ForceNew:     true,
			ValidateFunc: validation.IsUUID,
			ExactlyOneOf: []string{
				"subscription_id",
				"billing_scope_id",
			},
		},

		"tenant_id": {
			Description: "The ID of the Tenant to which the subscription belongs.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"subscription_owner_id": {
			Type:         pluginsdk.TypeString,
			Description:  "Owner ID of the subscription",
			Optional:     true,
			ForceNew:     true,
			RequiredWith: []string{"subscription_tenant_id"},
			ValidateFunc: validation.IsUUID,
		},

		"subscription_tenant_id": {
			Type:         pluginsdk.TypeString,
			Description:  "Tenant ID of the subscription",
			Optional:     true,
			ForceNew:     true,
			RequiredWith: []string{"subscription_owner_id"},
			ValidateFunc: validation.IsUUID,
		},

		"tags": commonschema.Tags(),
	}
}
