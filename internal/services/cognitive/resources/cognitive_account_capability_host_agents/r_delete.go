// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitive_account_capability_host_agents

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/accountcapabilityhost"
	"github.com/hashicorp/terraform-provider-azurerm/internal/locks"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	cognitiveclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cognitive/client"
)

func (r Resource) Delete() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := cognitiveclient.From(metadata.Client).AccountCapabilityHostClient

			id, err := accountcapabilityhost.ParseCapabilityHostID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			accountID := accountcapabilityhost.NewAccountID(id.SubscriptionId, id.ResourceGroupName, id.AccountName)
			locks.ByID(accountID.ID())
			defer locks.UnlockByID(accountID.ID())

			if err := client.DeleteThenPoll(ctx, *id); err != nil {
				return fmt.Errorf("deleting %s: %+v", id, err)
			}

			return nil
		},
	}
}
