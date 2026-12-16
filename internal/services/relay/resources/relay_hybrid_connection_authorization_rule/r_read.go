// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package relay_hybrid_connection_authorization_rule

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/relay/2021-11-01/hybridconnections"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	relayclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/relay/client"
)

func (r Resource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := relayclient.From(metadata.Client).HybridConnectionsClient

			id, err := hybridconnections.ParseHybridConnectionAuthorizationRuleID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			resp, err := client.GetAuthorizationRule(ctx, *id)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return metadata.MarkAsGone(id)
				}

				return fmt.Errorf("retrieving %s: %+v", *id, err)
			}

			keysResp, err := client.ListKeys(ctx, *id)
			if err != nil {
				log.Printf("[WARN] listing keys for %s: %+v\n", *id, err)
			}

			state := RelayHybridConnectionAuthorizationRuleResourceModel{
				Name:                 id.AuthorizationRuleName,
				HybridConnectionName: id.HybridConnectionName,
				ResourceGroupName:    id.ResourceGroupName,
				NamespaceName:        id.NamespaceName,
			}

			if model := resp.Model; model != nil {
				if props := model.Properties; props != nil {
					state.Listen, state.Send, state.Manage = flattenHybridConnectionAuthorizationRuleRights(props.Rights)
				}
			}

			if keysModel := keysResp.Model; keysModel != nil {
				state.PrimaryConnectionString = pointer.From(keysModel.PrimaryConnectionString)
				state.SecondaryConnectionString = pointer.From(keysModel.SecondaryConnectionString)
				state.PrimaryKey = pointer.From(keysModel.PrimaryKey)
				state.SecondaryKey = pointer.From(keysModel.SecondaryKey)
			}

			return metadata.Encode(&state)
		},
	}
}
