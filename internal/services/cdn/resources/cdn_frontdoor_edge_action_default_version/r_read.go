// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cdn_frontdoor_edge_action_default_version

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/edgeactions"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/edgeactionversions"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := metadata.Client.Cdn.EdgeActionVersionsClient

			id, err := edgeactionversions.ParseEdgeActionID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			existing, err := metadata.Client.Cdn.EdgeActionsClient.Get(ctx, edgeactions.NewEdgeActionID(id.SubscriptionId, id.ResourceGroupName, id.EdgeActionName))
			if err != nil {
				if response.WasNotFound(existing.HttpResponse) {
					return metadata.MarkAsGone(id)
				}
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			defaultVersion, err := findDefaultVersion(ctx, client, *id)
			if err != nil {
				return err
			}

			// the Edge Action has no versions left, so there's no default version to manage
			if defaultVersion == nil {
				return metadata.MarkAsGone(id)
			}

			state := EdgeActionDefaultVersionModel{
				CdnFrontDoorEdgeActionId:        id.ID(),
				CdnFrontDoorEdgeActionVersionId: defaultVersion.ID(),
				// not returned by the API, so this is empty after an import
				OriginalCdnFrontDoorEdgeActionVersionId: metadata.ResourceData.Get("original_cdn_frontdoor_edge_action_version_id").(string),
			}

			if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, id, pluginsdk.ResourceTypeForIdentityVirtual); err != nil {
				return err
			}

			return metadata.Encode(&state)
		},
	}
}
