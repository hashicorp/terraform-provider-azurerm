// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitive_account_capability_host_agents

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/accountcapabilityhost"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/locks"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	cognitiveclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cognitive/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := cognitiveclient.From(metadata.Client).AccountCapabilityHostClient

			var model CognitiveAccountCapabilityHostAgentsModel
			if err := metadata.Decode(&model); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			accountID, err := accountcapabilityhost.ParseAccountID(model.CognitiveAccountID)
			if err != nil {
				return err
			}

			locks.ByID(accountID.ID())
			defer locks.UnlockByID(accountID.ID())

			id := accountcapabilityhost.NewCapabilityHostID(accountID.SubscriptionId, accountID.ResourceGroupName, accountID.AccountName, "default")

			if !features.From(metadata.Client).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
				existing, err := client.Get(ctx, id)
				if err != nil && !response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("checking for existing %s: %+v", id, err)
				}

				if !response.WasNotFound(existing.HttpResponse) {
					return metadata.ResourceRequiresImport(r.ResourceType(), id)
				}
			}

			properties := accountcapabilityhost.CapabilityHostProperties{
				CapabilityHostKind: pointer.To(accountcapabilityhost.CapabilityHostKindAgents),
				CustomerSubnet:     pointer.ToOrNil(model.SubnetID),
				Description:        pointer.ToOrNil(model.Description),
			}

			if properties.AiServicesConnections, err = expandConnectionID(model.AiServicesConnectionID); err != nil {
				return err
			}

			if properties.StorageConnections, err = expandConnectionID(model.StorageConnectionID); err != nil {
				return err
			}

			if properties.ThreadStorageConnections, err = expandConnectionID(model.ThreadStorageConnectionID); err != nil {
				return err
			}

			if properties.VectorStoreConnections, err = expandConnectionID(model.VectorStoreConnectionID); err != nil {
				return err
			}

			payload := accountcapabilityhost.CapabilityHost{
				Properties: properties,
			}

			if err := client.CreateOrUpdateCallbackThenPoll(ctx, id, payload, metadata.SetIDAndIdentityCallback(&id)); err != nil {
				return fmt.Errorf("creating %s: %+v", id, err)
			}

			metadata.SetID(id)
			if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, &id); err != nil {
				return err
			}

			return nil
		},
	}
}
