// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package policy_definition

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/resources/2025-01-01/policydefinitions"
	policyclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/policy/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/policy/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourcePolicyDefinitionDelete(d *pluginsdk.ResourceData, meta any) error {
	client := policyclient.From(meta).PolicyDefinitionsClient
	ctx, cancel := timeouts.ForDelete(meta, d)
	defer cancel()

	oldId, err := parse.PolicyDefinitionID(d.Id())
	if err != nil {
		return err
	}

	switch scopeId := oldId.PolicyScopeId.(type) {
	case parse.ScopeAtManagementGroup:
		id := policydefinitions.NewProviders2PolicyDefinitionID(scopeId.ManagementGroupName, oldId.Name)
		if resp, err := client.DeleteAtManagementGroup(ctx, id); err != nil {
			if response.WasNotFound(resp.HttpResponse) {
				return nil
			}
			return fmt.Errorf("deleting %s: %+v", id, err)
		}
	case parse.ScopeAtSubscription:
		id := policydefinitions.NewProviderPolicyDefinitionID(scopeId.SubscriptionId, oldId.Name)
		if resp, err := client.Delete(ctx, id); err != nil {
			if response.WasNotFound(resp.HttpResponse) {
				return nil
			}
			return fmt.Errorf("deleting %s: %+v", id, err)
		}
	default:
		return fmt.Errorf("unsupported scope for policy definition ID `%s`: expected a subscription or management group scope", d.Id())
	}

	return nil
}
