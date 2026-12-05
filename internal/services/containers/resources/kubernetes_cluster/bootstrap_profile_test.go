// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_cluster

import (
	"testing"

	"github.com/hashicorp/go-azure-sdk/resource-manager/containerregistry/2025-11-01/registries"
	"github.com/hashicorp/go-cty/cty"
)

// Unit test included because Read falls back to prior state when raw cty config
// is null or contains unknown/null nested elements (e.g. during refresh or import),
// which cannot be reliably forced in acceptance tests alone.
func TestBootstrapProfileContainerRegistryIDConfigured(t *testing.T) {
	registryID := registries.NewRegistryID("00000000-0000-0000-0000-000000000000", "MC_cluster", "managed").ID()
	profileType := cty.Object(map[string]cty.Type{"container_registry_id": cty.String})
	for _, test := range []struct {
		name            string
		config          cty.Value
		stateRegistryID string
		want            bool
	}{
		{name: "omitted profile", config: cty.EmptyObjectVal},
		{name: "omitted registry ID", config: cty.ObjectVal(map[string]cty.Value{"bootstrap_profile": cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{"container_registry_id": cty.NullVal(cty.String)})})})},
		{name: "configured registry ID", config: cty.ObjectVal(map[string]cty.Value{"bootstrap_profile": cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{"container_registry_id": cty.StringVal(registryID)})})}), want: true},
		{name: "null config with configured state", config: cty.NullVal(cty.EmptyObject), stateRegistryID: registryID, want: true},
		{name: "null config without configured state", config: cty.NullVal(cty.EmptyObject)},
		{name: "omitted registry ID ignores state", config: cty.ObjectVal(map[string]cty.Value{"bootstrap_profile": cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{"container_registry_id": cty.NullVal(cty.String)})})}), stateRegistryID: registryID},
		{name: "unknown profile element uses state", config: cty.ObjectVal(map[string]cty.Value{"bootstrap_profile": cty.ListVal([]cty.Value{cty.UnknownVal(profileType)})}), stateRegistryID: registryID, want: true},
		{name: "unknown profile element without state", config: cty.ObjectVal(map[string]cty.Value{"bootstrap_profile": cty.ListVal([]cty.Value{cty.UnknownVal(profileType)})})},
		{name: "null profile element uses state", config: cty.ObjectVal(map[string]cty.Value{"bootstrap_profile": cty.ListVal([]cty.Value{cty.NullVal(profileType)})}), stateRegistryID: registryID, want: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := bootstrapProfileContainerRegistryIDConfigured(test.config, test.stateRegistryID); got != test.want {
				t.Fatalf("configured registry ID = %t, want %t", got, test.want)
			}
		})
	}
}
