// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_managed_namespace

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-06-01/fleetmanagednamespaces"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/kubernetesfleet"
)

func expandNamespace(model Model) *fleetmanagednamespaces.ManagedNamespaceProperties {
	props := &fleetmanagednamespaces.ManagedNamespaceProperties{}
	if len(model.Labels) != 0 {
		props.Labels = &model.Labels
	}
	if len(model.Annotations) != 0 {
		props.Annotations = &model.Annotations
	}
	if len(model.NetworkPolicy) != 0 {
		p := model.NetworkPolicy[0]
		props.DefaultNetworkPolicy = &fleetmanagednamespaces.NetworkPolicy{}
		if p.Ingress != "" {
			props.DefaultNetworkPolicy.Ingress = pointer.To(fleetmanagednamespaces.PolicyRule(p.Ingress))
		}
		if p.Egress != "" {
			props.DefaultNetworkPolicy.Egress = pointer.To(fleetmanagednamespaces.PolicyRule(p.Egress))
		}
	}
	if len(model.ResourceQuota) != 0 {
		q := model.ResourceQuota[0]
		props.DefaultResourceQuota = &fleetmanagednamespaces.ResourceQuota{
			CpuLimit:      kubernetesfleet.OptionalString(q.CpuLimit),
			CpuRequest:    kubernetesfleet.OptionalString(q.CpuRequest),
			MemoryLimit:   kubernetesfleet.OptionalString(q.MemoryLimit),
			MemoryRequest: kubernetesfleet.OptionalString(q.MemoryRequest),
		}
	}
	return props
}

func expandPlacement(p Placement) (*fleetmanagednamespaces.PropagationPolicy, error) {
	if len(p.ClusterNames) > 0 && len(p.Selector) > 0 {
		return nil, fmt.Errorf("placement_cluster_names and placement_selector cannot both be specified")
	}
	if len(p.ClusterNames) > 0 && p.Type != string(fleetmanagednamespaces.PlacementTypePickFixed) {
		return nil, fmt.Errorf("placement_cluster_names requires placement_type to be PickFixed")
	}
	if len(p.Selector) > 0 && p.Type != string(fleetmanagednamespaces.PlacementTypePickAll) {
		return nil, fmt.Errorf("placement_selector requires placement_type to be PickAll")
	}
	policy := &fleetmanagednamespaces.PlacementV1PlacementPolicy{}
	if p.Type != "" {
		policy.PlacementType = pointer.To(fleetmanagednamespaces.PlacementType(p.Type))
	}
	if p.Type == string(fleetmanagednamespaces.PlacementTypePickFixed) {
		clusterNames := p.ClusterNames
		if clusterNames == nil {
			clusterNames = []string{}
		}
		policy.ClusterNames = &clusterNames
	}
	if len(p.Toleration) > 0 {
		tolerations := make([]fleetmanagednamespaces.PlacementV1Toleration, 0, len(p.Toleration))
		for _, t := range p.Toleration {
			out := fleetmanagednamespaces.PlacementV1Toleration{Key: kubernetesfleet.OptionalString(t.Key), Value: kubernetesfleet.OptionalString(t.Value)}
			if t.Effect != "" {
				out.Effect = pointer.To(fleetmanagednamespaces.TaintEffect(t.Effect))
			}
			if t.Operator != "" {
				out.Operator = pointer.To(fleetmanagednamespaces.TolerationOperator(t.Operator))
			}
			tolerations = append(tolerations, out)
		}
		policy.Tolerations = &tolerations
	}
	if len(p.Selector) > 0 {
		terms := make([]fleetmanagednamespaces.PlacementV1ClusterSelectorTerm, 0, len(p.Selector))
		for _, s := range p.Selector {
			term := fleetmanagednamespaces.PlacementV1ClusterSelectorTerm{}
			if len(s.MatchLabels) > 0 || len(s.LabelMatchExpression) > 0 {
				term.LabelSelector = &fleetmanagednamespaces.MetaV1LabelSelector{}
				if len(s.MatchLabels) > 0 {
					term.LabelSelector.MatchLabels = &s.MatchLabels
				}
				if len(s.LabelMatchExpression) > 0 {
					expressions := make([]fleetmanagednamespaces.MetaV1LabelSelectorRequirement, 0, len(s.LabelMatchExpression))
					for _, e := range s.LabelMatchExpression {
						item := fleetmanagednamespaces.MetaV1LabelSelectorRequirement{Key: e.Key, Operator: fleetmanagednamespaces.LabelSelectorOperator(e.Operator)}
						if len(e.Values) > 0 {
							item.Values = &e.Values
						}
						expressions = append(expressions, item)
					}
					term.LabelSelector.MatchExpressions = &expressions
				}
			}
			if len(s.PropertyMatchExpression) > 0 {
				expressions := make([]fleetmanagednamespaces.PlacementV1PropertySelectorRequirement, 0, len(s.PropertyMatchExpression))
				for _, e := range s.PropertyMatchExpression {
					expressions = append(expressions, fleetmanagednamespaces.PlacementV1PropertySelectorRequirement{Name: e.Name, Operator: fleetmanagednamespaces.PropertySelectorOperator(e.Operator), Values: e.Values})
				}
				term.PropertySelector = &fleetmanagednamespaces.PlacementV1PropertySelector{MatchExpressions: expressions}
			}
			if term.LabelSelector == nil && term.PropertySelector == nil {
				return nil, fmt.Errorf("each placement selector must contain a label or property selector")
			}
			terms = append(terms, term)
		}
		policy.Affinity = &fleetmanagednamespaces.PlacementV1Affinity{
			ClusterAffinity: &fleetmanagednamespaces.PlacementV1ClusterAffinity{
				RequiredDuringSchedulingIgnoredDuringExecution: &fleetmanagednamespaces.PlacementV1ClusterSelector{ClusterSelectorTerms: terms},
			},
		}
	}
	return &fleetmanagednamespaces.PropagationPolicy{
		Type: fleetmanagednamespaces.PropagationTypePlacement,
		PlacementProfile: &fleetmanagednamespaces.PlacementProfile{
			DefaultClusterResourcePlacement: &fleetmanagednamespaces.PlacementV1ClusterResourcePlacementSpec{Policy: policy},
		},
	}, nil
}

func flattenNamespace(props *fleetmanagednamespaces.ManagedNamespaceProperties, model *Model) {
	if props == nil {
		return
	}
	model.Labels = pointer.From(props.Labels)
	model.Annotations = pointer.From(props.Annotations)
	if p := props.DefaultNetworkPolicy; p != nil {
		model.NetworkPolicy = []NetworkPolicy{{Ingress: pointer.FromEnum(p.Ingress), Egress: pointer.FromEnum(p.Egress)}}
	}
	if q := props.DefaultResourceQuota; q != nil {
		model.ResourceQuota = []ResourceQuota{{
			CpuLimit: pointer.From(q.CpuLimit), CpuRequest: pointer.From(q.CpuRequest),
			MemoryLimit: pointer.From(q.MemoryLimit), MemoryRequest: pointer.From(q.MemoryRequest),
		}}
	}
}

func flattenPlacement(p *fleetmanagednamespaces.PropagationPolicy) Placement {
	if p == nil || p.PlacementProfile == nil || p.PlacementProfile.DefaultClusterResourcePlacement == nil || p.PlacementProfile.DefaultClusterResourcePlacement.Policy == nil {
		return Placement{Type: string(fleetmanagednamespaces.PlacementTypePickAll)}
	}
	policy := p.PlacementProfile.DefaultClusterResourcePlacement.Policy
	out := Placement{Type: pointer.FromEnum(policy.PlacementType), ClusterNames: pointer.From(policy.ClusterNames)}
	if out.Type == "" {
		out.Type = string(fleetmanagednamespaces.PlacementTypePickAll)
	}
	if policy.Tolerations != nil {
		for _, t := range *policy.Tolerations {
			out.Toleration = append(out.Toleration, Toleration{
				Effect: pointer.FromEnum(t.Effect), Key: pointer.From(t.Key), Operator: pointer.FromEnum(t.Operator), Value: pointer.From(t.Value),
			})
		}
	}
	if policy.Affinity != nil && policy.Affinity.ClusterAffinity != nil && policy.Affinity.ClusterAffinity.RequiredDuringSchedulingIgnoredDuringExecution != nil {
		for _, term := range policy.Affinity.ClusterAffinity.RequiredDuringSchedulingIgnoredDuringExecution.ClusterSelectorTerms {
			selector := Selector{}
			if term.LabelSelector != nil {
				selector.MatchLabels = pointer.From(term.LabelSelector.MatchLabels)
				if term.LabelSelector.MatchExpressions != nil {
					for _, e := range *term.LabelSelector.MatchExpressions {
						selector.LabelMatchExpression = append(selector.LabelMatchExpression, LabelExpression{Key: e.Key, Operator: string(e.Operator), Values: pointer.From(e.Values)})
					}
				}
			}
			if term.PropertySelector != nil {
				for _, e := range term.PropertySelector.MatchExpressions {
					selector.PropertyMatchExpression = append(selector.PropertyMatchExpression, PropertyExpression{Name: e.Name, Operator: string(e.Operator), Values: e.Values})
				}
			}
			out.Selector = append(out.Selector, selector)
		}
	}
	return out
}
