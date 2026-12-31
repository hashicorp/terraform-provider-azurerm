// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cdn_frontdoor_edge_action_default_version

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/edgeactionversions"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := metadata.Client.Cdn.EdgeActionVersionsClient

			var config EdgeActionDefaultVersionModel
			if err := metadata.Decode(&config); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			id, err := edgeactionversions.ParseEdgeActionID(config.CdnFrontDoorEdgeActionId)
			if err != nil {
				return err
			}

			versionId, err := edgeactionversions.ParseVersionID(config.CdnFrontDoorEdgeActionVersionId)
			if err != nil {
				return err
			}

			// an Edge Action always has a default version once it has any versions, so there's no existing resource
			// to check for here - this resource only takes over managing which version that is
			original, err := findDefaultVersion(ctx, client, *id)
			if err != nil {
				return err
			}
			if original != nil {
				config.OriginalCdnFrontDoorEdgeActionVersionId = original.ID()
			}

			// saved before the swap, so that the original version isn't lost if waiting for the swap fails
			metadata.SetID(id)
			if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, id, pluginsdk.ResourceTypeForIdentityVirtual); err != nil {
				return err
			}
			if err := metadata.Encode(&config); err != nil {
				return fmt.Errorf("encoding: %+v", err)
			}

			return setDefaultVersion(ctx, client, *id, *versionId)
		},
	}
}
