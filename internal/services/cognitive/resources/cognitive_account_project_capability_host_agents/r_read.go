// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitive_account_project_capability_host_agents

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/accountcapabilityhost"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/projectcapabilityhost"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	cognitiveclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cognitive/client"
)

func (r Resource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := cognitiveclient.From(metadata.Client).ProjectCapabilityHostClient

			id, err := commonids.ParseCompositeResourceID(metadata.ResourceData.Id(), &projectcapabilityhost.ProjectCapabilityHostId{}, &accountcapabilityhost.CapabilityHostId{})
			if err != nil {
				return err
			}

			resp, err := client.Get(ctx, *id.First)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return metadata.MarkAsGone(id)
				}
				return fmt.Errorf("retrieving %s: %+v", id.First, err)
			}

			return r.flatten(metadata, id.First, id.Second, resp.Model)
		},
	}
}
