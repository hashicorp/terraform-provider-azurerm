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

func (r Resource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := metadata.Client.Cdn.EdgeActionVersionsClient

			id, err := edgeactionversions.ParseEdgeActionID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			var config EdgeActionDefaultVersionModel
			if err := metadata.Decode(&config); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			if metadata.ResourceData.HasChange("cdn_frontdoor_edge_action_version_id") {
				versionId, err := edgeactionversions.ParseVersionID(config.CdnFrontDoorEdgeActionVersionId)
				if err != nil {
					return err
				}

				// the original version is unknown after an import and may have been deleted since, in which case the
				// version being replaced is the one to revert to
				original, err := findOriginalVersion(ctx, client, config.OriginalCdnFrontDoorEdgeActionVersionId)
				if err != nil {
					return err
				}
				if original == nil {
					current, err := findDefaultVersion(ctx, client, *id)
					if err != nil {
						return err
					}
					if current != nil {
						config.OriginalCdnFrontDoorEdgeActionVersionId = current.ID()
						if err := metadata.Encode(&config); err != nil {
							return fmt.Errorf("encoding: %+v", err)
						}
					}
				}

				if err := setDefaultVersion(ctx, client, *id, *versionId); err != nil {
					return err
				}
			}

			return nil
		},
	}
}
