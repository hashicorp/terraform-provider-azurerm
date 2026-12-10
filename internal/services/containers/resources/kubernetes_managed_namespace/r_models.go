package kubernetes_managed_namespace

type KubernetesManagedNamespaceResourceModel struct {
	Name                string            `tfschema:"name"`
	Location            string            `tfschema:"location"`
	KubernetesClusterID string            `tfschema:"kubernetes_cluster_id"`
	ResourceQuota       []ResourceQuota   `tfschema:"resource_quota"`
	Tags                map[string]string `tfschema:"tags"`
}

type ResourceQuota struct {
	CPURequest    string `tfschema:"cpu_request"`
	CPULimit      string `tfschema:"cpu_limit"`
	MemoryRequest string `tfschema:"memory_request"`
	MemoryLimit   string `tfschema:"memory_limit"`
}

func (r Resource) ModelObject() any {
	return &KubernetesManagedNamespaceResourceModel{}
}
