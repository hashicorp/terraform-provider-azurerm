package kubernetes_managed_namespace

type kubernetesManagedNamespace struct {
	Name                string            `tfschema:"name"`
	Location            string            `tfschema:"location"`
	KubernetesClusterID string            `tfschema:"kubernetes_cluster_id"`
	Annotations         map[string]string `tfschema:"annotations"`
	AdoptionPolicy      string            `tfschema:"adoption_policy"`
	Labels              map[string]string `tfschema:"labels"`
	NetworkPolicy       []networkPolicy   `tfschema:"network_policy"`
	Tags                map[string]string `tfschema:"tags"`
	ResourceQuota       []resourceQuota   `tfschema:"resource_quota"`
}

type networkPolicy struct {
	Ingress string `tfschema:"ingress"`
	Egress  string `tfschema:"egress"`
}

type resourceQuota struct {
	CPURequest    string `tfschema:"cpu_request"`
	CPULimit      string `tfschema:"cpu_limit"`
	MemoryRequest string `tfschema:"memory_request"`
	MemoryLimit   string `tfschema:"memory_limit"`
}

func (r Resource) ModelObject() any {
	return &kubernetesManagedNamespace{}
}
