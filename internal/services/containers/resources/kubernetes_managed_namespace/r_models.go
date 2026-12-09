package kubernetes_managed_namespace

type KubernetesManagedNamespaceResourceModel struct {
	Name                string            `tfschema:"name"`
	Location            string            `tfschema:"location"`
	KubernetesClusterID string            `tfschema:"kubernetes_cluster_id"`
	Tags                map[string]string `tfschema:"tags"`
}

func (r Resource) ModelObject() any {
	return &KubernetesManagedNamespaceResourceModel{}
}
