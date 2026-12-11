// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package monitor_scheduled_query_rules_log

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// This test exists because the 2018-04-16 API treats `dimensions` as optional on a LogToMetric criteria, and Azure
// holds rules without any dimensions (they are imported with `dimension = []`). A configuration without any
// `dimension` block must therefore be accepted by the schema, otherwise such rules cannot be managed. This checks
// the behaviour of schema validation for that configuration rather than the schema definition itself.
func TestMonitorScheduledQueryRulesLogSchema_CriteriaWithoutDimensionIsValid(t *testing.T) {
	raw := map[string]any{
		"name":                "example",
		"resource_group_name": "example-rg",
		"location":            "westeurope",
		"data_source_id":      "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/example-rg/providers/Microsoft.OperationalInsights/workspaces/example-law",
		"criteria": []any{
			map[string]any{
				"metric_name": "Average_% Processor Time",
			},
		},
	}

	config := terraform.NewResourceConfigRaw(raw)
	diags := schema.InternalMap(monitorScheduledQueryRulesLogSchema()).Validate(config)
	if diags.HasError() {
		t.Fatalf("expected no validation errors for criteria without a dimension block, got: %+v", diags)
	}
}
