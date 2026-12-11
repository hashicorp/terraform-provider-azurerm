// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitive_account_capability_host_agents

import (
	"context"
	"fmt"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/accountcapabilityhost"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	cognitiveclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cognitive/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

//go:generate go run ../../../../tools/generator-tests resourceidentity -resource-name cognitive_account_capability_host_agents -known-values "name:default" -compare-values "subscription_id:cognitive_account_id,resource_group_name:cognitive_account_id,account_name:cognitive_account_id" -test-expect-non-empty

var (
	_ sdk.ResourceWithIdentity       = Resource{}
	_ sdk.ResourceWithCustomImporter = Resource{}
	_ sdk.ResourceWithCustomizeDiff  = Resource{}
)

type Resource struct{}

func (r Resource) CustomImporter() sdk.ResourceRunFunc {
	return func(ctx context.Context, metadata sdk.ResourceMetaData) error {
		client := cognitiveclient.From(metadata.Client).AccountCapabilityHostClient

		id, err := accountcapabilityhost.ParseCapabilityHostID(metadata.ResourceData.Id())
		if err != nil {
			return err
		}

		resp, err := client.Get(ctx, *id)
		if err != nil {
			return fmt.Errorf("retrieving %s: %+v", *id, err)
		}

		if model := resp.Model; model != nil && (model.Properties.CapabilityHostKind != nil && *model.Properties.CapabilityHostKind != accountcapabilityhost.CapabilityHostKindAgents) {
			return fmt.Errorf("%s has kind `%s` and cannot be imported into `%s`", *id, *model.Properties.CapabilityHostKind, r.ResourceType())
		}

		return nil
	}
}

func (r Resource) Identity() resourceids.ResourceId {
	return new(accountcapabilityhost.CapabilityHostId)
}

func (r Resource) ResourceType() string {
	return "azurerm_cognitive_account_capability_host_agents"
}

func (r Resource) Description() string {
	return "Manages a Cognitive Services (Microsoft Foundry) Account Capability Host of kind `Agents`, used to enable Foundry Agent Service at the account level."
}

func (r Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return accountcapabilityhost.ValidateCapabilityHostID
}
