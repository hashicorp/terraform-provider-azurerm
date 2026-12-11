// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitive_account_project_capability_host_agents

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/accountcapabilityhost"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/projectcapabilityhost"
	"github.com/hashicorp/terraform-provider-azurerm/internal/locks"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	cognitiveclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cognitive/client"
)

func (r Resource) Delete() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := cognitiveclient.From(metadata.Client).ProjectCapabilityHostClient

			id, err := commonids.ParseCompositeResourceID(metadata.ResourceData.Id(), &projectcapabilityhost.ProjectCapabilityHostId{}, &accountcapabilityhost.CapabilityHostId{})
			if err != nil {
				return err
			}

			projectID := projectcapabilityhost.NewProjectID(id.First.SubscriptionId, id.First.ResourceGroupName, id.First.AccountName, id.First.ProjectName)
			locks.ByID(projectID.ID())
			defer locks.UnlockByID(projectID.ID())

			if err := client.DeleteThenPoll(ctx, *id.First); err != nil {
				return fmt.Errorf("deleting %s: %+v", *id.First, err)
			}

			return nil
		},
	}
}
