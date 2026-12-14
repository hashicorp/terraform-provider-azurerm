// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_managed_namespace

type KubernetesManagedNamespaceResourceModel struct {
	Name                string            `tfschema:"name"`
	Location            string            `tfschema:"location"`
	KubernetesClusterID string            `tfschema:"kubernetes_cluster_id"`
	ResourceQuota       []ResourceQuota   `tfschema:"resource_quota"`
	AdoptionPolicy      string            `tfschema:"adoption_policy"`
	Annotations         map[string]string `tfschema:"annotations"`
	DeletePolicy        string            `tfschema:"delete_policy"`
	NetworkPolicy       []NetworkPolicy   `tfschema:"network_policy"`
	Tags                map[string]string `tfschema:"tags"`
}

type ResourceQuota struct {
	CPURequest    string `tfschema:"cpu_request"`
	CPULimit      string `tfschema:"cpu_limit"`
	MemoryRequest string `tfschema:"memory_request"`
	MemoryLimit   string `tfschema:"memory_limit"`
}

type NetworkPolicy struct {
	Egress  string `tfschema:"egress"`
	Ingress string `tfschema:"ingress"`
}

func (r Resource) ModelObject() any {
	return &KubernetesManagedNamespaceResourceModel{}
}
