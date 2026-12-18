// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package network_manager_ipam_pool

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/ipampools"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name which should be used for this Network Manager IPAM Pool.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringMatch(
				regexp.MustCompile(`^[a-zA-Z0-9\_\.\-]{1,64}$`),
				"`name` must be between 1 and 64 characters long and can only contain letters, numbers, underscores(_), periods(.), and hyphens(-).",
			),
		},

		"network_manager_id": commonschema.ResourceIDReferenceRequiredForceNew(&ipampools.NetworkManagerId{}, "Network Manager"),

		"location": commonschema.Location(),

		"address_prefixes": {
			Description: "A list of IPv4 or IPv6 IP address prefixes.",
			Type:        pluginsdk.TypeList,
			Required:    true,
			Elem: &pluginsdk.Schema{
				Type:         pluginsdk.TypeString,
				ValidateFunc: validation.IsCIDR,
			},
		},

		"display_name": {
			Description: "The display name for the Network Manager IPAM Pool.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			ValidateFunc: validation.StringMatch(
				regexp.MustCompile(`^[a-zA-Z0-9\_\.\-]{1,64}$`),
				"`display_name` must be between 1 and 64 characters long and can only contain letters, numbers, underscores(_), periods(.), and hyphens(-).",
			),
		},

		"parent_pool_name": {
			Description: "The name of the parent IPAM Pool.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringMatch(
				regexp.MustCompile(`^[a-zA-Z0-9\_\.\-]{1,64}$`),
				"`parent_pool_name` must be between 1 and 64 characters long and can only contain letters, numbers, underscores(_), periods(.), and hyphens(-).",
			),
		},

		"description": {
			Description:  "The description of the Network Manager IPAM Pool.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"tags": commonschema.Tags(),
	}
}

func (Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}

func (Resource) CustomizeDiff() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			rd := metadata.ResourceDiff
			if rd.Id() == "" || !rd.HasChange("address_prefixes") {
				return nil
			}

			// Terraform rejects an update planned with unknown values that becomes a replacement at apply time, so unknown values replace the pool.
			if !rd.GetRawConfig().AsValueMap()["address_prefixes"].IsWhollyKnown() {
				return rd.ForceNew("address_prefixes")
			}

			oldPrefixes, newPrefixes := rd.GetChange("address_prefixes")
			inPlace, err := addressPrefixesUpdatableInPlace(
				pointer.From(pluginsdk.ExpandStringSlice(oldPrefixes.([]any))),
				pointer.From(pluginsdk.ExpandStringSlice(newPrefixes.([]any))),
			)
			if err != nil {
				return fmt.Errorf("comparing `address_prefixes`: %+v", err)
			}

			if !inPlace {
				return rd.ForceNew("address_prefixes")
			}

			return nil
		},
	}
}
