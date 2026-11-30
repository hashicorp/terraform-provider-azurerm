// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_auto_upgrade_profile_test

import (
	"context"
	"testing"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2025-03-01/autoupgradeprofiles"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2025-03-01/fleetupdatestrategies"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/resources/kubernetes_fleet_auto_upgrade_profile"
)

// The API only accepts the strategy at creation, so a plan must replace the profile
// when a strategy is added, changed, or removed.
func TestKubernetesFleetAutoUpgradeProfileStrategyDiff(t *testing.T) {
	resource := kubernetes_fleet_auto_upgrade_profile.Resource{}
	wrapped := sdk.WrappedResource(resource)
	id := autoupgradeprofiles.NewAutoUpgradeProfileID("00000000-0000-0000-0000-000000000000", "example", "fleet", "profile")
	fleetID := commonids.NewKubernetesFleetID(id.SubscriptionId, id.ResourceGroupName, id.FleetName).ID()
	strategyID := fleetupdatestrategies.NewUpdateStrategyID(id.SubscriptionId, id.ResourceGroupName, id.FleetName, "strategy").ID()
	otherID := fleetupdatestrategies.NewUpdateStrategyID(id.SubscriptionId, id.ResourceGroupName, id.FleetName, "other").ID()
	for _, test := range []struct {
		name   string
		before string
		after  string
	}{
		{name: "remove", before: strategyID},
		{name: "add", after: strategyID},
		{name: "replace", before: strategyID, after: otherID},
	} {
		t.Run(test.name, func(t *testing.T) {
			metadata := sdk.NewResourceMetaData(nil, resource)
			metadata.SetID(id)
			if err := metadata.Encode(&kubernetes_fleet_auto_upgrade_profile.KubernetesFleetAutoUpgradeProfileResourceModel{
				Name: id.AutoUpgradeProfileName, KubernetesFleetManagerId: fleetID, Channel: "Stable",
				UpdateStrategyId: test.before, Enabled: true,
			}); err != nil {
				t.Fatal(err)
			}
			config := map[string]any{
				"name": id.AutoUpgradeProfileName, "kubernetes_fleet_manager_id": fleetID, "channel": "Stable",
			}
			if test.after != "" {
				config["update_strategy_id"] = test.after
			}
			diff, err := wrapped.SimpleDiff(context.Background(), metadata.ResourceData.State(), terraform.NewResourceConfigRaw(config), nil)
			if err != nil {
				t.Fatal(err)
			}
			if !diff.RequiresNew() || diff.Attributes["update_strategy_id"] == nil || !diff.Attributes["update_strategy_id"].RequiresNew {
				t.Fatalf("the create-only strategy reference must require replacement: %+v", diff)
			}
		})
	}
}
