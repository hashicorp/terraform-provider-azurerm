package relay_hybrid_connection_authorization_rule

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/relay/2021-11-01/hybridconnections"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	relayclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/relay/client"
)

func (r Resource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := relayclient.From(metadata.Client).HybridConnectionsClient

			id, err := hybridconnections.ParseHybridConnectionAuthorizationRuleID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			resp, err := client.GetAuthorizationRule(ctx, *id)
			if err != nil {
				return fmt.Errorf("retrieving %s: %+v", *id, err)
			}

			if resp.Model == nil {
				return fmt.Errorf("retrieving %s: `model` was nil", *id)
			}

			if resp.Model.Properties == nil {
				return fmt.Errorf("retrieving %s: `properties` was nil", *id)
			}

			existingModel := *resp.Model

			if metadata.ResourceData.HasChange("listen") {
				existingModel.Properties.Rights = expandHybridConnectionAuthorizationRuleRights(metadata.ResourceData)
			}

			if metadata.ResourceData.HasChange("manage") {
				existingModel.Properties.Rights = expandHybridConnectionAuthorizationRuleRights(metadata.ResourceData)
			}

			if metadata.ResourceData.HasChange("send") {
				existingModel.Properties.Rights = expandHybridConnectionAuthorizationRuleRights(metadata.ResourceData)
			}

			if _, err := client.CreateOrUpdateAuthorizationRule(ctx, *id, existingModel); err != nil {
				return fmt.Errorf("updating %s: %+v", *id, err)
			}
			return nil
		},
	}
}
