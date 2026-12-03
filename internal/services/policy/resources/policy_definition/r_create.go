// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package policy_definition

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/resources/2025-01-01/policydefinitions"
	"github.com/hashicorp/terraform-provider-azurerm/helpers/tf"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/custompollers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	mgmtGrpParse "github.com/hashicorp/terraform-provider-azurerm/internal/services/managementgroup/parse"
	policyclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/policy/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/policy/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourcePolicyDefinitionCreateUpdate(d *pluginsdk.ResourceData, meta any) error {
	client := policyclient.From(meta).PolicyDefinitionsClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForCreateUpdate(meta, d)
	defer cancel()

	name := d.Get("name").(string)

	var id resourceids.ResourceId
	if v, ok := d.GetOk("management_group_id"); ok {
		managementGroupId, err := mgmtGrpParse.ManagementGroupID(v.(string))
		if err != nil {
			return err
		}
		managementGroupName := managementGroupId.Name
		scopedId := policydefinitions.NewProviders2PolicyDefinitionID(managementGroupName, name)
		id = &scopedId
	} else {
		scopedId := policydefinitions.NewProviderPolicyDefinitionID(subscriptionId, name)
		id = &scopedId
	}

	if d.IsNewResource() && !features.From(meta).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
		resp, _, err := getPolicyDefinitionByID(ctx, client, id)
		if err != nil && !response.WasNotFound(resp) {
			return fmt.Errorf("checking for presence of existing policy definition `%s`: %+v", id.ID(), err)
		}

		if !response.WasNotFound(resp) {
			return tf.ImportAsExistsError("azurerm_policy_definition", id.ID())
		}
	}

	properties := policydefinitions.PolicyDefinitionProperties{
		DisplayName: pointer.To(d.Get("display_name").(string)),
		Description: pointer.To(d.Get("description").(string)),
		PolicyType:  pointer.ToEnum[policydefinitions.PolicyType](d.Get("policy_type").(string)),
		Mode:        pointer.To(d.Get("mode").(string)),
	}

	if policyRuleString := d.Get("policy_rule").(string); policyRuleString != "" {
		policyRule, err := pluginsdk.ExpandJsonFromString(policyRuleString)
		if err != nil {
			return fmt.Errorf("expanding JSON for `policy_rule`: %+v", err)
		}
		var iPolicyRule any = policyRule
		properties.PolicyRule = &iPolicyRule
	}

	if metaDataString := d.Get("metadata").(string); metaDataString != "" {
		metaData, err := pluginsdk.ExpandJsonFromString(metaDataString)
		if err != nil {
			return fmt.Errorf("expanding JSON for `metadata`: %+v", err)
		}
		var iMetadata any = metaData
		properties.Metadata = &iMetadata
	}

	if parametersString := d.Get("parameters").(string); parametersString != "" {
		params, err := expandParameterDefinitionsValueForPolicyDefinition(parametersString)
		if err != nil {
			return fmt.Errorf("expanding JSON for `parameters`: %+v", err)
		}
		properties.Parameters = params
	}

	parameters := policydefinitions.PolicyDefinition{
		Name:       pointer.To(name),
		Properties: &properties,
	}

	switch typedId := id.(type) {
	case *policydefinitions.ProviderPolicyDefinitionId:
		if _, err := client.CreateOrUpdate(ctx, *typedId, parameters); err != nil {
			return fmt.Errorf("creating/updating %s: %+v", typedId, err)
		}
	case *policydefinitions.Providers2PolicyDefinitionId:
		if _, err := client.CreateOrUpdateAtManagementGroup(ctx, *typedId, parameters); err != nil {
			return fmt.Errorf("creating/updating %s: %+v", typedId, err)
		}
	default:
		return fmt.Errorf("unsupported ID type: %T", id)
	}

	// Policy Definitions are eventually consistent; wait for them to stabilize
	log.Printf("[DEBUG] Waiting for Policy Definition %q to become available", name)
	poller := custompollers.NewEventualConsistencyPoller(10, func(pollerCtx context.Context) (*http.Response, error) {
		resp, _, err := getPolicyDefinitionByID(pollerCtx, client, id)
		if err == nil && resp == nil {
			return nil, fmt.Errorf("retrieving %s: HTTP response was nil", id)
		}
		return resp, err
	}, &custompollers.EventualConsistencyPollerOptions{
		Interval:              10 * time.Second,
		TargetStatusCode:      pointer.To(http.StatusOK),
		RetryErrorStatusCodes: []int{http.StatusNotFound},
	})
	if err := poller.PollUntilDone(ctx); err != nil {
		return fmt.Errorf("waiting for Policy Definition %q to become available: %+v", name, err)
	}

	resourceId, err := parse.PolicyDefinitionID(id.ID())
	if err != nil {
		return err
	}

	d.SetId(resourceId.Id)

	return resourcePolicyDefinitionRead(d, meta)
}
