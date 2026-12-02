// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cloudhealth

import (
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cloudhealth/2026-11-01/entities"
)

// TestIsDefaultRootEntity checks the guard that decides whether Create can adopt the root Entity without an import.
// A false positive overwrites a root that was already changed. A false negative blocks adoption of a new or reset root.
func TestIsDefaultRootEntity(t *testing.T) {
	base := func() *entities.Entity {
		return &entities.Entity{
			Properties: &entities.EntityProperties{
				DisplayName:    pointer.To("example-model"),
				CanvasPosition: &entities.EntityCoordinates{X: 0, Y: 0},
				Impact:         pointer.To(entities.EntityImpactStandard),
			},
		}
	}

	withProps := func(mutate func(*entities.EntityProperties)) *entities.Entity {
		e := base()
		mutate(e.Properties)
		return e
	}

	resetMixed := resetRootEntityPayload("Example-Model")

	testData := []struct {
		name            string
		healthModelName string
		model           *entities.Entity
		expected        bool
	}{
		{
			name:            "untouched service default root",
			healthModelName: "example-model",
			model:           base(),
			expected:        true,
		},
		{
			name:            "untouched root for mixed-case health model",
			healthModelName: "Example-Model",
			model:           base(),
			expected:        true,
		},
		{
			name:            "reset root payload round-trips as default",
			healthModelName: "Example-Model",
			model:           &resetMixed,
			expected:        true,
		},
		{
			name:            "succeeded provisioning state is allowed",
			healthModelName: "example-model",
			model: withProps(func(p *entities.EntityProperties) {
				p.ProvisioningState = pointer.To(entities.HealthModelProvisioningStateSucceeded)
			}),
			expected: true,
		},
		{
			name:            "failed provisioning state is rejected",
			healthModelName: "example-model",
			model: withProps(func(p *entities.EntityProperties) {
				p.ProvisioningState = pointer.To(entities.HealthModelProvisioningStateFailed)
			}),
			expected: false,
		},
		{
			name:            "display name differing only in case is treated as customized",
			healthModelName: "Example-Model",
			model: withProps(func(p *entities.EntityProperties) {
				p.DisplayName = pointer.To("Example-Model")
			}),
			expected: false,
		},
		{
			name:            "absent display name from minimal managed root is treated as customized",
			healthModelName: "example-model",
			model: withProps(func(p *entities.EntityProperties) {
				p.DisplayName = nil
			}),
			expected: false,
		},
		{
			name:            "moved canvas position is treated as customized",
			healthModelName: "example-model",
			model: withProps(func(p *entities.EntityProperties) {
				p.CanvasPosition = &entities.EntityCoordinates{X: 120, Y: 0}
			}),
			expected: false,
		},
		{
			name:            "absent canvas position is treated as customized",
			healthModelName: "example-model",
			model: withProps(func(p *entities.EntityProperties) {
				p.CanvasPosition = nil
			}),
			expected: false,
		},
		{
			name:            "non-standard impact is treated as customized",
			healthModelName: "example-model",
			model: withProps(func(p *entities.EntityProperties) {
				p.Impact = pointer.To(entities.EntityImpactLimited)
			}),
			expected: false,
		},
		{
			name:            "zero health objective is treated as customized",
			healthModelName: "example-model",
			model: withProps(func(p *entities.EntityProperties) {
				p.HealthObjective = pointerToFloat(0)
			}),
			expected: false,
		},
		{
			name:            "icon is treated as customized",
			healthModelName: "example-model",
			model: withProps(func(p *entities.EntityProperties) {
				p.Icon = &entities.IconDefinition{IconName: "StorageAccount"}
			}),
			expected: false,
		},
		{
			name:            "alert is treated as customized",
			healthModelName: "example-model",
			model: withProps(func(p *entities.EntityProperties) {
				p.Alerts = &entities.EntityAlerts{
					Unhealthy: &entities.AlertConfiguration{Severity: entities.AlertSeveritySevOne},
				}
			}),
			expected: false,
		},
		{
			name:            "dependency signal group is treated as customized",
			healthModelName: "example-model",
			model: withProps(func(p *entities.EntityProperties) {
				p.SignalGroups = &entities.SignalGroups{
					Dependencies: &entities.DependenciesSignalGroupV2{AggregationType: entities.AggregationTypeWorstOf},
				}
			}),
			expected: false,
		},
		{
			name:            "external signal group is treated as customized",
			healthModelName: "example-model",
			model: withProps(func(p *entities.EntityProperties) {
				p.SignalGroups = &entities.SignalGroups{
					External: &entities.ExternalSignalGroup{},
				}
			}),
			expected: false,
		},
		{
			name:            "signal aggregation group is treated as customized",
			healthModelName: "example-model",
			model: withProps(func(p *entities.EntityProperties) {
				p.SignalAggregationGroups = &[]entities.SignalAggregationGroup{{Name: "group1"}}
			}),
			expected: false,
		},
		{
			name:            "tags are treated as customized",
			healthModelName: "example-model",
			model: withProps(func(p *entities.EntityProperties) {
				p.Tags = &map[string]string{"env": "prod"}
			}),
			expected: false,
		},
		{
			name:            "discovered entity is rejected",
			healthModelName: "example-model",
			model: withProps(func(p *entities.EntityProperties) {
				p.DiscoveredBy = pointer.To("rule1")
			}),
			expected: false,
		},
		{
			name:            "nil model is rejected",
			healthModelName: "example-model",
			model:           nil,
			expected:        false,
		},
	}

	for _, v := range testData {
		t.Run(v.name, func(t *testing.T) {
			if got := isDefaultRootEntity(v.model, v.healthModelName); got != v.expected {
				t.Fatalf("isDefaultRootEntity() = %t, want %t", got, v.expected)
			}
		})
	}
}
