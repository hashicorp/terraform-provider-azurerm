// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package servicebus_subscription_rule

import (
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/servicebus/2026-01-01/rules"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

//go:generate go run ../../../../tools/generator-tests resourceidentity -test-name "basicSqlFilter" -properties "name" -compare-values "namespace_name:subscription_id,resource_group_name:subscription_id,subscription_name:subscription_id,topic_name:subscription_id"

const serviceBusSubscriptionRuleResourceName = "azurerm_servicebus_subscription_rule"

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages a ServiceBus Subscription Rule.",
		Create:      resourceServiceBusSubscriptionRuleCreateUpdate,
		Read:        resourceServiceBusSubscriptionRuleRead,
		Update:      resourceServiceBusSubscriptionRuleCreateUpdate,
		Delete:      resourceServiceBusSubscriptionRuleDelete,

		Identity: &schema.ResourceIdentity{
			SchemaFunc: pluginsdk.GenerateIdentitySchema(&rules.RuleId{}),
		},

		Importer: pluginsdk.ImporterValidatingIdentity(&rules.RuleId{}),

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		Schema: resourceServicebusSubscriptionRuleSchema(),
	}
}
