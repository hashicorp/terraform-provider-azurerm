// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_managed_namespace

type Model struct {
	Name                     string            `tfschema:"name"`
	KubernetesFleetManagerId string            `tfschema:"kubernetes_fleet_manager_id"`
	Location                 string            `tfschema:"location"`
	Tags                     map[string]any    `tfschema:"tags"`
	AdoptionPolicy           string            `tfschema:"adoption_policy"`
	DeletePolicy             string            `tfschema:"delete_policy"`
	Labels                   map[string]string `tfschema:"labels"`
	Annotations              map[string]string `tfschema:"annotations"`
	NetworkPolicy            []NetworkPolicy   `tfschema:"default_network_policy"`
	ResourceQuota            []ResourceQuota   `tfschema:"default_resource_quota"`
	PlacementType            string            `tfschema:"placement_type"`
	ClusterNames             []string          `tfschema:"placement_cluster_names"`
	Selector                 []Selector        `tfschema:"placement_selector"`
	Toleration               []Toleration      `tfschema:"placement_toleration"`
}

func (model Model) placement() Placement {
	return Placement{
		Type:         model.PlacementType,
		ClusterNames: model.ClusterNames,
		Selector:     model.Selector,
		Toleration:   model.Toleration,
	}
}

type NetworkPolicy struct {
	Ingress string `tfschema:"ingress"`
	Egress  string `tfschema:"egress"`
}

type ResourceQuota struct {
	CpuLimit      string `tfschema:"cpu_limit"`
	CpuRequest    string `tfschema:"cpu_request"`
	MemoryLimit   string `tfschema:"memory_limit"`
	MemoryRequest string `tfschema:"memory_request"`
}

type Placement struct {
	Type         string
	ClusterNames []string
	Selector     []Selector
	Toleration   []Toleration
}

type Selector struct {
	MatchLabels             map[string]string    `tfschema:"match_labels"`
	LabelMatchExpression    []LabelExpression    `tfschema:"label_match_expression"`
	PropertyMatchExpression []PropertyExpression `tfschema:"property_match_expression"`
}

type LabelExpression struct {
	Key      string   `tfschema:"key"`
	Operator string   `tfschema:"operator"`
	Values   []string `tfschema:"values"`
}

type PropertyExpression struct {
	Name     string   `tfschema:"name"`
	Operator string   `tfschema:"operator"`
	Values   []string `tfschema:"values"`
}

type Toleration struct {
	Effect   string `tfschema:"effect"`
	Key      string `tfschema:"key"`
	Operator string `tfschema:"operator"`
	Value    string `tfschema:"value"`
}
