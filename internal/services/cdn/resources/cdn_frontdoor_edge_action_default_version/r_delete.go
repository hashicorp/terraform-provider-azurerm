// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cdn_frontdoor_edge_action_default_version

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/edgeactionversions"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
)

func (Resource) Delete() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := metadata.Client.Cdn.EdgeActionVersionsClient

			id, err := edgeactionversions.ParseEdgeActionID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			var state EdgeActionDefaultVersionModel
			if err := metadata.Decode(&state); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			// the default version can't be unset, nor deleted while other versions exist, so revert to the version which
			// was the default before. If that version is unknown or gone the default is left unchanged, since picking
			// another one would send live traffic to a version the user didn't select
			original, err := findOriginalVersion(ctx, client, state.OriginalCdnFrontDoorEdgeActionVersionId)
			if err != nil {
				return err
			}
			if original == nil {
				return nil
			}

			if err := setDefaultVersion(ctx, client, *id, *original); err != nil {
				return fmt.Errorf("reverting to the original default version: %+v", err)
			}

			return nil
		},
	}
}
