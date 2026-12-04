// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package servicebus_topic_authorization_rule

import (
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/servicebus/2026-01-01/topics"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/servicebus/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

//go:generate go run ../../../../tools/generator-tests resourceidentity -properties "name" -compare-values "subscription_id:topic_id,resource_group_name:topic_id,namespace_name:topic_id,topic_name:topic_id" -test-name base -test-params "true,true,true"

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages a ServiceBus Topic authorization Rule within a ServiceBus Topic.",
		Create:      resourceServiceBusTopicAuthorizationRuleCreateUpdate,
		Read:        resourceServiceBusTopicAuthorizationRuleRead,
		Update:      resourceServiceBusTopicAuthorizationRuleCreateUpdate,
		Delete:      resourceServiceBusTopicAuthorizationRuleDelete,

		Identity: &schema.ResourceIdentity{
			SchemaFunc: pluginsdk.GenerateIdentitySchema(&topics.TopicAuthorizationRuleId{}),
		},

		Importer: pluginsdk.ImporterValidatingIdentity(&topics.TopicAuthorizationRuleId{}),

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		Schema: helpers.AuthorizationRuleSchemaFrom(resourceServiceBusTopicAuthorizationRuleSchema()),

		CustomizeDiff: pluginsdk.CustomizeDiffShim(helpers.AuthorizationRuleCustomizeDiff),
	}
}
