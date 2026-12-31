// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cdn_frontdoor_edge_action_default_version

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/edgeactionversions"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"cdn_frontdoor_edge_action_id": {
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: edgeactionversions.ValidateEdgeActionID,
		},

		"cdn_frontdoor_edge_action_version_id": {
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: edgeactionversions.ValidateVersionID,
		},
	}
}

func (Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		// recorded so that the default version can be reverted when this resource is deleted
		"original_cdn_frontdoor_edge_action_version_id": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},
	}
}

func (Resource) CustomizeDiff() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			edgeActionIdRaw := metadata.ResourceDiff.Get("cdn_frontdoor_edge_action_id").(string)
			versionIdRaw := metadata.ResourceDiff.Get("cdn_frontdoor_edge_action_version_id").(string)

			// either value may be unknown until apply, in which case it can only be checked by the API
			if edgeActionIdRaw == "" || versionIdRaw == "" {
				return nil
			}

			edgeActionId, err := edgeactionversions.ParseEdgeActionIDInsensitively(edgeActionIdRaw)
			if err != nil {
				return err
			}

			versionId, err := edgeactionversions.ParseVersionIDInsensitively(versionIdRaw)
			if err != nil {
				return err
			}

			parentOfVersion := edgeactionversions.NewEdgeActionID(versionId.SubscriptionId, versionId.ResourceGroupName, versionId.EdgeActionName)
			if !strings.EqualFold(parentOfVersion.ID(), edgeActionId.ID()) {
				return fmt.Errorf("`cdn_frontdoor_edge_action_version_id` must be a version of the Edge Action specified in `cdn_frontdoor_edge_action_id` (%s)", edgeActionId)
			}

			return nil
		},
	}
}
