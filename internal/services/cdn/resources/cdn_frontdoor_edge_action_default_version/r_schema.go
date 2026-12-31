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

		"cdn_frontdoor_edge_action_version_id_on_destroy": {
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: edgeactionversions.ValidateVersionID,
		},
	}
}

func (Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}

func (Resource) CustomizeDiff() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			edgeActionIdRaw := metadata.ResourceDiff.Get("cdn_frontdoor_edge_action_id").(string)
			if edgeActionIdRaw == "" {
				// unknown until apply, in which case the versions can only be checked by the API
				return nil
			}

			edgeActionId, err := edgeactionversions.ParseEdgeActionIDInsensitively(edgeActionIdRaw)
			if err != nil {
				return err
			}

			for _, key := range []string{"cdn_frontdoor_edge_action_version_id", "cdn_frontdoor_edge_action_version_id_on_destroy"} {
				versionIdRaw := metadata.ResourceDiff.Get(key).(string)
				if versionIdRaw == "" {
					// not set, or unknown until apply
					continue
				}

				versionId, err := edgeactionversions.ParseVersionIDInsensitively(versionIdRaw)
				if err != nil {
					return err
				}

				parentOfVersion := edgeactionversions.NewEdgeActionID(versionId.SubscriptionId, versionId.ResourceGroupName, versionId.EdgeActionName)
				if !strings.EqualFold(parentOfVersion.ID(), edgeActionId.ID()) {
					return fmt.Errorf("`%s` must be a version of the Edge Action specified in `cdn_frontdoor_edge_action_id` (%s)", key, edgeActionId)
				}
			}

			return nil
		},
	}
}
