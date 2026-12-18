// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package function_app_active_slot

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/web/2025-05-01/webapps"
	"github.com/hashicorp/go-azure-sdk/sdk/client/pollers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/locks"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	appserviceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/appservice/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/appservice/custompollers"
)

func (r Resource) Create() sdk.ResourceFunc { // azignore:AZR024 - an app always has an active slot, this swaps it
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			var activeSlot FunctionAppActiveSlotModel

			if err := metadata.Decode(&activeSlot); err != nil {
				return err
			}

			client := appserviceclient.From(metadata.Client).WebAppsClient
			id, err := webapps.ParseSlotID(activeSlot.SlotID)
			if err != nil {
				return err
			}
			appId := commonids.NewAppServiceID(id.SubscriptionId, id.ResourceGroupName, id.SiteName)

			app, err := client.Get(ctx, appId)
			if err != nil {
				if response.WasNotFound(app.HttpResponse) {
					return fmt.Errorf("%s was not found", id)
				}
				return fmt.Errorf("reading %s: %+v", id, err)
			}

			csmSlotEntity := webapps.CsmSlotEntity{
				TargetSlot:   id.SlotName,
				PreserveVnet: activeSlot.OverwriteNetworking,
			}

			locks.ByID(appId.ID())
			defer locks.UnlockByID(appId.ID())

			if _, err := client.SwapSlotWithProduction(ctx, appId, csmSlotEntity); err != nil {
				return fmt.Errorf("making %s the active slot: %+v", id.SlotName, err)
			}

			pollerType := custompollers.NewAppServiceActiveSlotPoller(client, appId, *id)
			poller := pollers.NewPoller(pollerType, 10*time.Second, pollers.DefaultNumberOfDroppedConnectionsToAllow)
			if err := poller.PollUntilDone(ctx); err != nil {
				return err
			}

			metadata.SetID(appId)

			return nil
		},
	}
}
