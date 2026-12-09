package kubernetes_managed_namespace

type KubernetesManagedNamespace struct {
	Name                string `tfschema:"name"`
	Location            string `tfschema:"location"`
	KubernetesClusterID string `tfschema:"kubernetes_cluster_id"`
}

func (r Resource) ModelObject() any {
	return &KubernetesManagedNamespace{}
}
