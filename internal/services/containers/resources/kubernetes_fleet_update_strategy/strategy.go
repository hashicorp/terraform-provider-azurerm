// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_update_strategy

import (
	"regexp"

	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

type Gate struct {
	DisplayName string `tfschema:"display_name"`
	Type        string `tfschema:"type"`
}

func GateSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"type": {
					Description:  "The type of gate.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringInSlice([]string{"Approval"}, false),
				},
				"display_name": {
					Description: "The display name of the gate.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
				},
			},
		},
	}
}

func Concurrency(value *string, defaultValue string) string {
	if value == nil {
		return defaultValue
	}
	return *value
}

func ConcurrencySchema(defaultValue string) *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Description:  "The maximum number or percentage of clusters that can be upgraded concurrently.",
		Type:         pluginsdk.TypeString,
		Optional:     true,
		Default:      defaultValue,
		ValidateFunc: validation.StringMatch(regexp.MustCompile(`^([1-9][0-9]*|([1-9]|[1-9][0-9]|100)%)$`), "must be a positive number or a percentage from 1% to 100%"),
	}
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
