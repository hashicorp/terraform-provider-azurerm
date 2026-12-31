// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cdn_frontdoor_edge_action_default_version

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/edgeactionversions"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
)

func (Resource) Delete() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := metadata.Client.Cdn.EdgeActionVersionsClient

			var state EdgeActionDefaultVersionModel
			if err := metadata.Decode(&state); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			// an Edge Action with versions always has a default version, which can't be unset. Changing it affects live
			// traffic, so it's left unchanged unless the user selected the version to switch to
			if state.CdnFrontDoorEdgeActionVersionIdOnDestroy == "" {
				return nil
			}

			id, err := edgeactionversions.ParseEdgeActionID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			versionId, err := edgeactionversions.ParseVersionID(state.CdnFrontDoorEdgeActionVersionIdOnDestroy)
			if err != nil {
				return err
			}

			existing, err := client.Get(ctx, *versionId)
			if err != nil {
				// the version was deleted outside of Terraform, so there's nothing to switch to
				if response.WasNotFound(existing.HttpResponse) {
					return nil
				}
				return fmt.Errorf("retrieving %s: %+v", versionId, err)
			}

			return setDefaultVersion(ctx, client, *id, *versionId)
		},
	}
}
