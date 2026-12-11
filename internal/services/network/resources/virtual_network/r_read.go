// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package virtual_network

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/virtualnetworks"
	networkclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceVirtualNetworkRead(d *pluginsdk.ResourceData, meta any) error {
	client := networkclient.From(meta).VirtualNetworks
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id, err := commonids.ParseVirtualNetworkID(d.Id())
	if err != nil {
		return err
	}

	resp, err := client.Get(ctx, *id, virtualnetworks.DefaultGetOperationOptions())
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			d.SetId("")
			return nil
		}
		return fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	if err := resourceVirtualNetworkFlatten(d, *id, resp.Model); err != nil {
		return fmt.Errorf("encoding %s: %+v", *id, err)
	}

	return nil
}

func resourceVirtualNetworkSchemaSubnetHash(subnetResource *pluginsdk.Resource) pluginsdk.SchemaSetFunc {
	baseHash := pluginsdk.HashResource(subnetResource)

	return func(v any) int {
		m, ok := v.(map[string]any)
		if !ok {
			return 0
		}

		// Sort service endpoints by (service, network_identifier) so their order doesn't affect the set hash.
		if endpoints, ok := m["service_endpoint"].([]any); ok && len(endpoints) > 1 {
			sorted := slices.Clone(endpoints)
			slices.SortFunc(sorted, compareServiceEndpointMaps)

			m = maps.Clone(m)
			m["service_endpoint"] = sorted
		}

		return baseHash(m)
	}
}

// virtualNetworkSubnetServiceEndpointDiffSuppress suppresses reorder-only diffs on
// `subnet.<hash>.service_endpoint` when diffSet runs its `all = true` pass (e.g. when a sibling subnet changes).
func virtualNetworkSubnetServiceEndpointDiffSuppress(k, _, _ string, d *pluginsdk.ResourceData) bool {
	if d == nil {
		return false
	}

	// k is of the form "subnet.<hash>.service_endpoint.<idx>.<field>" or "subnet.<hash>.service_endpoint.#"
	parts := strings.Split(k, ".")
	if len(parts) < 3 || parts[0] != "subnet" || parts[2] != "service_endpoint" {
		return false
	}

	hash, err := strconv.Atoi(parts[1])
	if err != nil {
		return false
	}

	// Read from the top-level "subnet" set rather than "subnet.<hash>.service_endpoint":
	// d.GetChange on a removed set element's sub-key falls back to state via ReadFieldMerge,
	// which would falsely suppress removal of the old set element and leave a corrupt partial subnet.
	oldRaw, newRaw := d.GetChange("subnet")
	oldSet, okOld := oldRaw.(*pluginsdk.Set)
	newSet, okNew := newRaw.(*pluginsdk.Set)
	if !okOld || !okNew {
		return false
	}

	findEndpointsByHash := func(s *pluginsdk.Set) ([]any, bool) {
		for _, elem := range s.List() {
			if s.F(elem) == hash {
				m, ok := elem.(map[string]any)
				if !ok {
					return nil, false
				}
				endpoints, ok := m["service_endpoint"].([]any)
				return endpoints, ok
			}
		}
		return nil, false
	}

	oldList, foundOld := findEndpointsByHash(oldSet)
	newList, foundNew := findEndpointsByHash(newSet)
	if !foundOld || !foundNew || len(oldList) == 0 || len(oldList) != len(newList) {
		return false
	}

	oldSorted := slices.Clone(oldList)
	newSorted := slices.Clone(newList)
	slices.SortFunc(oldSorted, compareServiceEndpointMaps)
	slices.SortFunc(newSorted, compareServiceEndpointMaps)

	return slices.EqualFunc(oldSorted, newSorted, func(a, b any) bool {
		return compareServiceEndpointMaps(a, b) == 0
	})
}

func compareServiceEndpointMaps(a, b any) int {
	aMap, _ := a.(map[string]any)
	bMap, _ := b.(map[string]any)

	aService, _ := aMap["service"].(string)
	bService, _ := bMap["service"].(string)
	aNetworkId, _ := aMap["network_identifier"].(string)
	bNetworkId, _ := bMap["network_identifier"].(string)

	return cmp.Or(
		strings.Compare(aService, bService),
		strings.Compare(aNetworkId, bNetworkId),
	)
}

func getExistingSubnet(ctx context.Context, client virtualnetworks.VirtualNetworksClient, id commonids.VirtualNetworkId, subnetName string) (*virtualnetworks.Subnet, error) {
	resp, err := client.Get(ctx, id, virtualnetworks.DefaultGetOperationOptions())
	if err != nil {
		// The Subnet doesn't exist when the Virtual Network doesn't exist
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(virtualnetworks.Subnet{}), nil
		}
		// raise an error if there was an issue other than 404 in getting subnet properties
		return nil, err
	}

	if model := resp.Model; model != nil {
		if props := model.Properties; props != nil {
			for _, subnet := range pointer.From(props.Subnets) {
				if subnetName == pointer.From(subnet.Name) {
					// Return it directly rather than copy the fields to prevent potential uncovered properties (for example, `ServiceEndpoints` mentioned in #1619)
					return pointer.To(subnet), nil
				}
			}
		}
	}

	return pointer.To(virtualnetworks.Subnet{}), nil
}
