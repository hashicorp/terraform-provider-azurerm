// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package policy_definition

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/resources/2025-01-01/policydefinitions"
	mgmtGrpParse "github.com/hashicorp/terraform-provider-azurerm/internal/services/managementgroup/parse"
	policyclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/policy/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/policy/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/policy/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourcePolicyDefinitionRead(d *pluginsdk.ResourceData, meta any) error {
	client := policyclient.From(meta).PolicyDefinitionsClient
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	oldId, err := parse.PolicyDefinitionID(d.Id())
	if err != nil {
		return err
	}

	var id resourceids.ResourceId
	managementGroupName := ""
	var managementGroupId mgmtGrpParse.ManagementGroupId
	switch scopeId := oldId.PolicyScopeId.(type) {
	case parse.ScopeAtManagementGroup:
		managementGroupId = mgmtGrpParse.NewManagementGroupId(scopeId.ManagementGroupName)
		managementGroupName = managementGroupId.Name
		scopedId := policydefinitions.NewProviders2PolicyDefinitionID(managementGroupName, oldId.Name)
		id = &scopedId
	case parse.ScopeAtSubscription:
		scopedId := policydefinitions.NewProviderPolicyDefinitionID(scopeId.SubscriptionId, oldId.Name)
		id = &scopedId
	default:
		return fmt.Errorf("unsupported scope for policy definition ID `%s`: expected a subscription or management group scope", d.Id())
	}

	resp, model, err := getPolicyDefinitionByID(ctx, client, id)
	if err != nil {
		if response.WasNotFound(resp) {
			d.SetId("")
			return nil
		}

		return fmt.Errorf("reading policy definition: %+v", err)
	}

	d.Set("name", oldId.Name)

	d.Set("management_group_id", "")
	if managementGroupName != "" {
		d.Set("management_group_id", managementGroupId.ID())
	}

	if model != nil {
		if props := model.Properties; props != nil {
			d.Set("policy_type", pointer.FromEnum(props.PolicyType))
			d.Set("mode", props.Mode)
			d.Set("display_name", props.DisplayName)
			d.Set("description", props.Description)

			if policyRuleStr := helpers.FlattenJSON(pointer.From(props.PolicyRule)); policyRuleStr != "" {
				d.Set("policy_rule", policyRuleStr)
				roleIDs, _ := helpers.GetPolicyRoleDefinitionIDs(policyRuleStr)
				d.Set("role_definition_ids", roleIDs)
			}

			if metadataStr := helpers.FlattenJSON(pointer.From(props.Metadata)); metadataStr != "" {
				d.Set("metadata", metadataStr)
			}

			if parametersStr, err := flattenParameterDefinitionsValueToStringForPolicyDefinition(props.Parameters); err == nil {
				d.Set("parameters", parametersStr)
			} else {
				return fmt.Errorf("flattening policy definition parameters: %+v", err)
			}
		}
	}

	return nil
}
