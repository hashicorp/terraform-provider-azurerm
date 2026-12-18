// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_managed_namespace

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-06-01/fleetmanagednamespaces"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the managed namespace.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},
		"kubernetes_fleet_manager_id": commonschema.ResourceIDReferenceRequiredForceNew(&commonids.KubernetesFleetId{}, "Kubernetes Fleet Manager"),
		"location":                    commonschema.Location(),
		"tags":                        commonschema.Tags(),
		"adoption_policy": {
			Description:  "How an existing namespace with the same name is adopted.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringInSlice(fleetmanagednamespaces.PossibleValuesForAdoptionPolicy(), false),
		},
		"delete_policy": {
			Description:  "Whether the namespace and its contents are deleted from member clusters when management is removed.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringInSlice(fleetmanagednamespaces.PossibleValuesForDeletePolicy(), false),
		},
		"labels":      stringMapSchema("Labels applied to the managed namespace."),
		"annotations": stringMapSchema("Annotations applied to the managed namespace."),
		"default_network_policy": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{Schema: map[string]*pluginsdk.Schema{
				"ingress": {
					Description:  "The default ingress policy.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringInSlice(fleetmanagednamespaces.PossibleValuesForPolicyRule(), false),
				},
				"egress": {
					Description:  "The default egress policy.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringInSlice(fleetmanagednamespaces.PossibleValuesForPolicyRule(), false),
				},
			}},
		},
		"default_resource_quota": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{Schema: map[string]*pluginsdk.Schema{
				"cpu_limit":      quotaField("CPU limit."),
				"cpu_request":    quotaField("CPU request."),
				"memory_limit":   quotaField("Memory limit."),
				"memory_request": quotaField("Memory request."),
			}},
		},
		"placement_type": {
			Description:  "The type of member selection used for placement.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Default:      string(fleetmanagednamespaces.PlacementTypePickAll),
			ValidateFunc: validation.StringInSlice(fleetmanagednamespaces.PossibleValuesForPlacementType(), false),
		},
		"placement_cluster_names": stringList("Fleet member names selected for placement.", false),
		"placement_selector":      selectorSchema(),
		"placement_toleration":    tolerationSchema(),
	}
}

func (Resource) Attributes() map[string]*pluginsdk.Schema { return map[string]*pluginsdk.Schema{} }

func stringMapSchema(description string) *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Description: description,
		Type:        pluginsdk.TypeMap,
		Optional:    true,
		Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
	}
}

func quotaField(description string) *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Description:  description,
		Type:         pluginsdk.TypeString,
		Optional:     true,
		ValidateFunc: validation.StringIsNotEmpty,
	}
}

func stringList(description string, required bool) *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Description: description,
		Type:        pluginsdk.TypeList,
		Required:    required,
		Optional:    !required,
		Elem: &pluginsdk.Schema{
			Type:         pluginsdk.TypeString,
			ValidateFunc: validation.StringIsNotEmpty,
		},
	}
}

func selectorSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		Elem: &pluginsdk.Resource{Schema: map[string]*pluginsdk.Schema{
			"match_labels": stringMapSchema("Labels that must match the member cluster."),
			"label_match_expression": {
				Type:     pluginsdk.TypeList,
				Optional: true,
				Elem: &pluginsdk.Resource{Schema: map[string]*pluginsdk.Schema{
					"key": {
						Description:  "The label key.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"operator": {
						Description:  "The label selector operator.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(fleetmanagednamespaces.PossibleValuesForLabelSelectorOperator(), false),
					},
					"values": stringList("Values for the label selector.", false),
				}},
			},
			"property_match_expression": {
				Type:     pluginsdk.TypeList,
				Optional: true,
				Elem: &pluginsdk.Resource{Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description:  "The property name.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"operator": {
						Description:  "The property selector operator.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(fleetmanagednamespaces.PossibleValuesForPropertySelectorOperator(), false),
					},
					"values": stringList("Values for the property selector.", true),
				}},
			},
		}},
	}
}

func tolerationSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		Elem: &pluginsdk.Resource{Schema: map[string]*pluginsdk.Schema{
			"effect": {
				Description:  "The taint effect to tolerate.",
				Type:         pluginsdk.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice(fleetmanagednamespaces.PossibleValuesForTaintEffect(), false),
			},
			"key": {
				Description: "The taint key.",
				Type:        pluginsdk.TypeString,
				Optional:    true,
			},
			"operator": {
				Description:  "The toleration operator.",
				Type:         pluginsdk.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice(fleetmanagednamespaces.PossibleValuesForTolerationOperator(), false),
			},
			"value": {
				Description: "The taint value.",
				Type:        pluginsdk.TypeString,
				Optional:    true,
			},
		}},
	}
}
