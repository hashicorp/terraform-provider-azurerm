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
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	cognitiveclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cognitive/client"
)

func (r Resource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := cognitiveclient.From(metadata.Client).ProjectCapabilityHostClient

			var model CognitiveAccountProjectCapabilityHostAgentsModel
			if err := metadata.Decode(&model); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			projectID, err := projectcapabilityhost.ParseProjectID(model.CognitiveAccountProjectID)
			if err != nil {
				return err
			}

			accountCapabilityHostID, err := accountcapabilityhost.ParseCapabilityHostID(model.CognitiveAccountCapabilityHostAgentsID)
			if err != nil {
				return err
			}

			id := commonids.NewCompositeResourceID(
				new(projectcapabilityhost.NewProjectCapabilityHostID(projectID.SubscriptionId, projectID.ResourceGroupName, projectID.AccountName, projectID.ProjectName, "default")),
				accountCapabilityHostID,
			)

			if !features.From(metadata.Client).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
				existing, err := client.Get(ctx, *id.First)
				if err != nil && !response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("checking for existing %s: %+v", id.First, err)
				}

				if !response.WasNotFound(existing.HttpResponse) {
					return metadata.ResourceRequiresImport(r.ResourceType(), id)
				}
			}

			properties := projectcapabilityhost.ProjectCapabilityHostProperties{}

			if properties.AiServicesConnections, err = expandConnectionID(model.AIServicesConnectionID); err != nil {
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

			payload := projectcapabilityhost.ProjectCapabilityHost{
				Properties: properties,
			}

			if err := client.CreateOrUpdateCallbackThenPoll(ctx, *id.First, payload, metadata.SetIDAndIdentityCallback(&id)); err != nil {
				return fmt.Errorf("creating %s: %+v", id.First, err)
			}

			metadata.SetID(id)

			return nil
		},
	}
}
