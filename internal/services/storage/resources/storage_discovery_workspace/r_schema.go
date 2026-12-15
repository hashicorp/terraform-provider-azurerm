// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_discovery_workspace

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/storagediscovery/2025-09-01/storagediscoveryworkspaces"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the Discovery workspace.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.StorageDiscoveryWorkspaceName(),
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"location": commonschema.Location(),

		"scope": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MinItems: 1,
			MaxItems: 10,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"display_name": {
						Description:  "The display name for this scope. Cannot start or end with a number, space, or hyphen, and cannot contain consecutive hyphens or spaces.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validate.StorageDiscoveryScopeDisplayName(),
					},

					"resource_types": {
						Description: "A set of Azure resource type strings to include in this scope.",
						Type:        pluginsdk.TypeSet,
						Required:    true,
						MinItems:    1,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
							ValidateFunc: validation.StringInSlice(
								storagediscoveryworkspaces.PossibleValuesForStorageDiscoveryResourceType(),
								false,
							),
						},
					},

					"tag_keys_only": {
						Description: "A set of tag keys used to filter resources. Resources with any of these tag keys will be included.",
						Type:        pluginsdk.TypeSet,
						Optional:    true,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validation.StringIsNotEmpty,
						},
					},

					"tags": {
						Description: "A map of tag key-value pairs that resources must have to be included in this scope.",
						Type:        pluginsdk.TypeMap,
						Optional:    true,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},
				},
			},
		},

		"workspace_roots": {
			Description: "A set of top-level Azure resource identifiers (Subscription IDs or Resource Group IDs) where Storage Discovery initiates its scan for Storage Accounts. You cannot specify both a subscription and its child Resource Group.",
			Type:        pluginsdk.TypeSet,
			Required:    true,
			ForceNew:    true,
			MinItems:    1,
			MaxItems:    100,
			Elem: &pluginsdk.Schema{
				Type:         pluginsdk.TypeString,
				ValidateFunc: validation.Any(commonids.ValidateSubscriptionID, commonids.ValidateResourceGroupID),
			},
		},

		"description": {
			Description:  "A description for the Discovery workspace resource.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringLenBetween(0, 1024),
		},

		"sku": {
			Description: "The Storage Discovery pricing plan.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Default:     string(storagediscoveryworkspaces.StorageDiscoverySkuStandard),
			ValidateFunc: validation.StringInSlice(
				storagediscoveryworkspaces.PossibleValuesForStorageDiscoverySku(),
				false,
			),
		},

		"tags": commonschema.Tags(),
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}

func (r Resource) CustomizeDiff() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			diff := metadata.ResourceDiff

			if err := validateStorageDiscoveryScopes(diff.Get("scope")); err != nil {
				return err
			}

			if diff.HasChange("scope") {
				oldScopes, newScopes := diff.GetChange("scope")
				if replacementPath := storageDiscoveryScopeReplacementPath(oldScopes, newScopes); replacementPath != "" {
					if err := diff.ForceNew(replacementPath); err != nil {
						return err
					}
				}
			}

			workspaceRootsRaw := diff.Get("workspace_roots")
			if workspaceRootsRaw == nil {
				return nil
			}

			workspaceRootsSet := workspaceRootsRaw.(*pluginsdk.Set)
			workspaceRoots := make([]string, 0)
			for _, item := range workspaceRootsSet.List() {
				workspaceRoots = append(workspaceRoots, item.(string))
			}

			subscriptionIDs := make(map[string]bool)
			resourceGroupIDs := make([]commonids.ResourceGroupId, 0)

			for _, rootID := range workspaceRoots {
				if subscriptionID, err := commonids.ParseSubscriptionID(rootID); err == nil {
					subscriptionIDs[strings.ToLower(subscriptionID.SubscriptionId)] = true
					continue
				}

				if resourceGroupID, err := commonids.ParseResourceGroupID(rootID); err == nil {
					resourceGroupIDs = append(resourceGroupIDs, *resourceGroupID)
				}
			}

			for _, rgID := range resourceGroupIDs {
				if subscriptionIDs[strings.ToLower(rgID.SubscriptionId)] {
					return fmt.Errorf("cannot specify both subscription ID `/subscriptions/%s` and its child resource group ID `%s` in `workspace_roots`", rgID.SubscriptionId, rgID.ID())
				}
			}

			return nil
		},
	}
}
