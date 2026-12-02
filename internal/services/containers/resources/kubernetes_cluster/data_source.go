// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_cluster

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/zones"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-07-01/managedclusters"
	"github.com/hashicorp/go-azure-sdk/resource-manager/operationalinsights/2020-08-01/workspaces"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	containersclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/kubernetes"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Managed Kubernetes Cluster (AKS).",
		Read:        dataSourceKubernetesClusterRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		Schema: map[string]*pluginsdk.Schema{
			"name": {
				Description: "The name of the managed Kubernetes Cluster.",
				Type:        pluginsdk.TypeString,
				Required:    true,
			},

			"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

			"location": commonschema.LocationComputed(),

			"aci_connector_linux": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"subnet_name": {
							Description: "The subnet name for the virtual nodes to run.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
					},
				},
			},

			"agent_pool_profile": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"name": {
							Description: "The name assigned to this pool of agents.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},

						"type": {
							Description: "The type of the Agent Pool.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},

						"count": {
							Description: "The number of Agents (VMs) in the Pool.",
							Type:        pluginsdk.TypeInt,
							Computed:    true,
						},

						"max_count": {
							Description: "Maximum number of nodes for auto-scaling.",
							Type:        pluginsdk.TypeInt,
							Computed:    true,
						},

						"min_count": {
							Description: "Minimum number of nodes for auto-scaling.",
							Type:        pluginsdk.TypeInt,
							Computed:    true,
						},

						"auto_scaling_enabled": {
							Description: "If the auto-scaler is enabled.",
							Type:        pluginsdk.TypeBool,
							Computed:    true,
						},

						"vm_size": {
							Description: "The size of each VM in the Agent Pool (e.g. `Standard_F1`).",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},

						"tags": commonschema.TagsDataSource(),

						"os_disk_size_gb": {
							Description: "The size of the Agent VM's Operating System Disk in GB.",
							Type:        pluginsdk.TypeInt,
							Computed:    true,
						},

						"vnet_subnet_id": {
							Description: "The ID of the Subnet where the Agents in the Pool are provisioned.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},

						"os_type": {
							Description: "The Operating System used for the Agents.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},

						"orchestrator_version": {
							Description: "Kubernetes version used for the Agents.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},

						"max_pods": {
							Description: "The maximum number of pods that can run on each agent.",
							Type:        pluginsdk.TypeInt,
							Computed:    true,
						},

						"node_labels": {
							Type:     pluginsdk.TypeMap,
							Computed: true,
							Elem: &pluginsdk.Schema{
								Type: pluginsdk.TypeString,
							},
						},

						"node_taints": {
							Type:     pluginsdk.TypeList,
							Computed: true,
							Elem:     &pluginsdk.Schema{Type: pluginsdk.TypeString},
						},

						"node_public_ip_enabled": {
							Description: "If the Public IPs for the nodes in this Agent Pool are enabled.",
							Type:        pluginsdk.TypeBool,
							Computed:    true,
						},

						"node_public_ip_prefix_id": {
							Description: "Resource ID for the Public IP Addresses Prefix for the nodes in this Agent Pool.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},

						"upgrade_settings": helpers.UpgradeSettingsForDataSourceSchema(),

						"zones": commonschema.ZonesMultipleComputed(),
					},
				},
			},

			"azure_active_directory_role_based_access_control": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"tenant_id": {
							Description: "The Tenant ID used for Azure Active Directory Application.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},

						"azure_rbac_enabled": {
							Description: "Whether Role Based Access Control based on Azure AD is enabled.",
							Type:        pluginsdk.TypeBool,
							Computed:    true,
						},

						"admin_group_object_ids": {
							Description: "A list of Object IDs of Azure Active Directory Groups which should have Admin Role on the Cluster.",
							Type:        pluginsdk.TypeList,
							Computed:    true,
							Elem: &pluginsdk.Schema{
								Type: pluginsdk.TypeString,
							},
						},
					},
				},
			},

			"azure_policy_enabled": {
				Description: "Whether Azure Policy is enabled on this managed Kubernetes Cluster.",
				Type:        pluginsdk.TypeBool,
				Computed:    true,
			},

			"bootstrap_profile": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"artifact_source": {
							Description: "The source from which artifacts are pulled during bootstrap.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},

						"container_registry_id": {
							Description: "The ID of the Azure Container Registry used for caching artifacts during bootstrap.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
					},
				},
			},

			"current_kubernetes_version": {
				Description: "Contains the current version of Kubernetes running on the Cluster.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"dns_prefix": {
				Description: "The DNS Prefix of the managed Kubernetes cluster.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"fqdn": {
				Description: "The FQDN of the Azure Kubernetes Managed Cluster.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"http_application_routing_enabled": {
				Description: "Whether HTTP Application Routing is enabled for this managed Kubernetes Cluster.",
				Type:        pluginsdk.TypeBool,
				Computed:    true,
			},

			"http_application_routing_zone_name": {
				Description: "The Zone Name of the HTTP Application Routing.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"ingress_application_gateway": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"gateway_id": {
							Description: "The ID of the Application Gateway integrated with the ingress controller of this Kubernetes Cluster. This attribute is only set when gateway_id is specified when configuring the `ingress_application_gateway` addon.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
						"gateway_name": {
							Type:     pluginsdk.TypeString,
							Computed: true,
						},
						"subnet_cidr": {
							Description: "The subnet CIDR used to create an Application Gateway, which in turn will be integrated with the ingress controller of this Kubernetes Cluster. This attribute is only set when `subnet_cidr` is specified when configuring the `ingress_application_gateway` addon.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
						"subnet_id": {
							Description: "The ID of the subnet on which to create an Application Gateway, which in turn will be integrated with the ingress controller of this Kubernetes Cluster. This attribute is only set when `subnet_id` is specified when configuring the `ingress_application_gateway` addon.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
						"effective_gateway_id": {
							Description: "The ID of the Application Gateway associated with the ingress controller deployed to this Kubernetes Cluster.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
						"ingress_application_gateway_identity": {
							Type:     pluginsdk.TypeList,
							Computed: true,
							Elem: &pluginsdk.Resource{
								Schema: map[string]*pluginsdk.Schema{
									"client_id": {
										Description: "The Client ID of the user-defined Managed Identity used by the Application Gateway.",
										Type:        pluginsdk.TypeString,
										Computed:    true,
									},
									"object_id": {
										Description: "The Object ID of the user-defined Managed Identity used by the Application Gateway.",
										Type:        pluginsdk.TypeString,
										Computed:    true,
									},
									"user_assigned_identity_id": {
										Description: "The ID of the User Assigned Identity used by the Application Gateway.",
										Type:        pluginsdk.TypeString,
										Computed:    true,
									},
								},
							},
						},
					},
				},
			},

			"key_vault_secrets_provider": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"secret_rotation_enabled": {
							Description: "Whether secret rotation is enabled.",
							Type:        pluginsdk.TypeBool,
							Computed:    true,
						},
						"secret_rotation_interval": {
							Description: "The interval to poll for secret rotation.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
						"secret_identity": {
							Type:     pluginsdk.TypeList,
							Computed: true,
							Elem: &pluginsdk.Resource{
								Schema: map[string]*pluginsdk.Schema{
									"client_id": {
										Description: "The Client ID of the user-defined Managed Identity used by the Secret Provider.",
										Type:        pluginsdk.TypeString,
										Computed:    true,
									},
									"object_id": {
										Description: "The Object ID of the user-defined Managed Identity used by the Secret Provider.",
										Type:        pluginsdk.TypeString,
										Computed:    true,
									},
									"user_assigned_identity_id": {
										Description: "The ID of the User Assigned Identity used by the Secret Provider.",
										Type:        pluginsdk.TypeString,
										Computed:    true,
									},
								},
							},
						},
					},
				},
			},

			"api_server_authorized_ip_ranges": {
				Description: "The IP ranges to whitelist for incoming traffic to the primaries.",
				Type:        pluginsdk.TypeSet,
				Computed:    true,
				Elem: &pluginsdk.Schema{
					Type: pluginsdk.TypeString,
				},
			},

			"disk_encryption_set_id": {
				Description: "The ID of the Disk Encryption Set used for the Nodes and Volumes.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"microsoft_defender": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"log_analytics_workspace_id": {
							Description: "The ID of the Log Analytics Workspace which Microsoft Defender uses to send audit logs to.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
					},
				},
			},

			"oms_agent": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"log_analytics_workspace_id": {
							Description: "The ID of the Log Analytics Workspace to which the OMS Agent should send data.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
						"msi_auth_for_monitoring_enabled": {
							Description: "Whether Managed Identity authentication for monitoring is enabled.",
							Type:        pluginsdk.TypeBool,
							Computed:    true,
						},
						"retina_flow_logs_enabled": {
							Description: "Whether Retina Flow Logs collection is enabled.",
							Type:        pluginsdk.TypeBool,
							Computed:    true,
						},
						"oms_agent_identity": {
							Type:     pluginsdk.TypeList,
							Computed: true,
							Elem: &pluginsdk.Resource{
								Schema: map[string]*pluginsdk.Schema{
									"client_id": {
										Description: "The Client ID of the user-defined Managed Identity used by the OMS Agents.",
										Type:        pluginsdk.TypeString,
										Computed:    true,
									},
									"object_id": {
										Description: "The Object ID of the user-defined Managed Identity used by the OMS Agents.",
										Type:        pluginsdk.TypeString,
										Computed:    true,
									},
									"user_assigned_identity_id": {
										Description: "The ID of the User Assigned Identity used by the OMS Agents.",
										Type:        pluginsdk.TypeString,
										Computed:    true,
									},
								},
							},
						},
					},
				},
			},

			"open_service_mesh_enabled": {
				Description: "Whether Open Service Mesh is enabled for this managed Kubernetes Cluster.",
				Type:        pluginsdk.TypeBool,
				Computed:    true,
			},

			"private_cluster_enabled": {
				Description: "If the cluster has the Kubernetes API only exposed on internal IP addresses.",
				Type:        pluginsdk.TypeBool,
				Computed:    true,
			},

			"private_fqdn": {
				Description: "The FQDN of this Kubernetes Cluster when Private Link has been enabled. This name is only resolvable inside the Virtual Network where the Azure Kubernetes Service is located.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"identity": commonschema.SystemOrUserAssignedIdentityComputed(),

			"key_management_service": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"key_vault_key_id": {
							Description: "Identifier of Azure Key Vault Key. See [key identifier format](https://learn.microsoft.com/azure/key-vault/general/about-keys-secrets-certificates#vault-name-and-object-name) for more details.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
						"key_vault_network_access": {
							Description: "Network access of the Key Vault. `Public` means the Key Vault allows public access from all networks. `Private` means the Key Vault disables public access and enables Private Link.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
					},
				},
			},

			"kubernetes_version": {
				Description: "The version of Kubernetes used on the managed Kubernetes Cluster.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"workload_autoscaler_profile": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"keda_enabled": {
							Type:     pluginsdk.TypeBool,
							Computed: true,
						},

						"vertical_pod_autoscaler_enabled": {
							Type:     pluginsdk.TypeBool,
							Computed: true,
						},
					},
				},
			},

			"workload_identity_enabled": {
				Type:     pluginsdk.TypeBool,
				Computed: true,
			},

			"kube_admin_config": {
				Description: "This is only available when Role Based Access Control with Azure Active Directory is enabled and local accounts are not disabled.",
				Type:        pluginsdk.TypeList,
				Computed:    true,
				Sensitive:   true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"host": {
							Description: "The Kubernetes cluster server host.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
							Sensitive:   true,
						},
						"username": {
							Description: "A username used to authenticate to the Kubernetes cluster.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
							Sensitive:   true,
						},
						"password": {
							Description: "A password or token used to authenticate to the Kubernetes cluster.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
							Sensitive:   true,
						},
						"client_certificate": {
							Description: "Base64 encoded public certificate used by clients to authenticate to the Kubernetes cluster.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
							Sensitive:   true,
						},
						"client_key": {
							Description: "Base64 encoded private key used by clients to authenticate to the Kubernetes cluster.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
							Sensitive:   true,
						},
						"cluster_ca_certificate": {
							Description: "Base64 encoded public CA certificate used as the root of trust for the Kubernetes cluster.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
							Sensitive:   true,
						},
					},
				},
			},

			"kube_admin_config_raw": {
				Description: "Raw Kubernetes config for the admin account to be used by [kubectl](https://kubernetes.io/docs/reference/kubectl/overview/) and other compatible tools. This is only available when Role Based Access Control with Azure Active Directory is enabled and local accounts are not disabled.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
				Sensitive:   true,
			},

			"kube_config": {
				Type:      pluginsdk.TypeList,
				Computed:  true,
				Sensitive: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"host": {
							Description: "The Kubernetes cluster server host.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
							Sensitive:   true,
						},
						"username": {
							Description: "A username used to authenticate to the Kubernetes cluster.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
							Sensitive:   true,
						},
						"password": {
							Description: "A password or token used to authenticate to the Kubernetes cluster.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
							Sensitive:   true,
						},
						"client_certificate": {
							Description: "Base64 encoded public certificate used by clients to authenticate to the Kubernetes cluster.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
							Sensitive:   true,
						},
						"client_key": {
							Description: "Base64 encoded private key used by clients to authenticate to the Kubernetes cluster.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
							Sensitive:   true,
						},
						"cluster_ca_certificate": {
							Description: "Base64 encoded public CA certificate used as the root of trust for the Kubernetes cluster.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
							Sensitive:   true,
						},
					},
				},
			},

			"kube_config_raw": {
				Description: "Base64 encoded Kubernetes configuration.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
				Sensitive:   true,
			},

			"kubelet_identity": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"client_id": {
							Description: "The Client ID of the user-defined Managed Identity assigned to the Kubelets.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
						"object_id": {
							Description: "The Object ID of the user-defined Managed Identity assigned to the Kubelets.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
						"user_assigned_identity_id": {
							Description: "The ID of the User Assigned Identity assigned to the Kubelets.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
					},
				},
			},

			"linux_profile": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"admin_username": {
							Description: "The username associated with the administrator account of the managed Kubernetes Cluster.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
						"ssh_key": {
							Type:     pluginsdk.TypeList,
							Computed: true,

							Elem: &pluginsdk.Resource{
								Schema: map[string]*pluginsdk.Schema{
									"key_data": {
										Description: "The Public SSH Key used to access the cluster.",
										Type:        pluginsdk.TypeString,
										Computed:    true,
									},
								},
							},
						},
					},
				},
			},

			"windows_profile": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"admin_username": {
							Description: "The username associated with the administrator account of the Windows VMs.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
					},
				},
			},

			"network_profile": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"network_plugin": {
							Description: "Network plugin used such as `azure` or `kubenet`.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},

						"network_policy": {
							Description: "Network policy to be used with Azure CNI. e.g. `calico` or `azure`.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},

						"service_cidr": {
							Description: "Network range used by the Kubernetes service.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},

						"dns_service_ip": {
							Description: "IP address within the Kubernetes service address range used by cluster service discovery (kube-dns).",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},

						"docker_bridge_cidr": {
							Description: "IP address (in CIDR notation) used as the Docker bridge IP address on nodes.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},

						"pod_cidr": {
							Description: "The CIDR used for pod IP addresses.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},

						"load_balancer_sku": {
							Type:     pluginsdk.TypeString,
							Computed: true,
						},

						"outbound_type": {
							Description: "The outbound (egress) routing method which is used for cluster egress traffic.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
					},
				},
			},

			"node_resource_group": {
				Description: "Auto-generated Resource Group containing AKS Cluster resources.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"node_resource_group_id": {
				Description: "The ID of the Resource Group containing the resources for this Managed Kubernetes Cluster.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"oidc_issuer_enabled": {
				Description: "Whether the OIDC feature is enabled or disabled.",
				Type:        pluginsdk.TypeBool,
				Computed:    true,
			},

			"oidc_issuer_url": {
				Description: "The OIDC issuer URL that is associated with the cluster.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"role_based_access_control_enabled": {
				Description: "Whether Role Based Access Control is enabled for this managed Kubernetes Cluster.",
				Type:        pluginsdk.TypeBool,
				Computed:    true,
			},

			"service_principal": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"client_id": {
							Description: "The Client ID of the Service Principal used by this Managed Kubernetes Cluster.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
					},
				},
			},

			"storage_profile": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"blob_driver_enabled": {
							Type:     pluginsdk.TypeBool,
							Computed: true,
						},
						"disk_driver_enabled": {
							Type:     pluginsdk.TypeBool,
							Computed: true,
						},
						"file_driver_enabled": {
							Type:     pluginsdk.TypeBool,
							Computed: true,
						},
						"snapshot_controller_enabled": {
							Type:     pluginsdk.TypeBool,
							Computed: true,
						},
					},
				},
			},

			"service_mesh_profile": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"mode": {
							Description: "The mode of the service mesh.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
						"internal_ingress_gateway_enabled": {
							Description: "Whether Istio Internal Ingress Gateway is enabled.",
							Type:        pluginsdk.TypeBool,
							Computed:    true,
						},
						"external_ingress_gateway_enabled": {
							Description: "Whether Istio External Ingress Gateway is enabled.",
							Type:        pluginsdk.TypeBool,
							Computed:    true,
						},
						"certificate_authority": {
							Type:     pluginsdk.TypeList,
							Computed: true,
							Elem: &pluginsdk.Resource{
								Schema: map[string]*pluginsdk.Schema{
									"key_vault_id": {
										Description: "The resource ID of the Key Vault.",
										Type:        pluginsdk.TypeString,
										Computed:    true,
									},
									"root_cert_object_name": {
										Description: "The root certificate object name in Azure Key Vault.",
										Type:        pluginsdk.TypeString,
										Computed:    true,
									},
									"cert_chain_object_name": {
										Description: "The certificate chain object name in Azure Key Vault.",
										Type:        pluginsdk.TypeString,
										Computed:    true,
									},
									"cert_object_name": {
										Description: "The intermediate certificate object name in Azure Key Vault.",
										Type:        pluginsdk.TypeString,
										Computed:    true,
									},
									"key_object_name": {
										Description: "The intermediate certificate private key object name in Azure Key Vault.",
										Type:        pluginsdk.TypeString,
										Computed:    true,
									},
								},
							},
						},
						"revisions": {
							Description: "List of revisions of the Istio control plane. When an upgrade is not in progress, this holds one value. When canary upgrade is in progress, this can only hold two consecutive values. [Learn More](https://learn.microsoft.com/azure/aks/istio-upgrade).",
							Type:        pluginsdk.TypeList,
							Computed:    true,
							Elem: &pluginsdk.Schema{
								Type: pluginsdk.TypeString,
							},
						},
					},
				},
			},

			"tags": commonschema.TagsDataSource(),
		},
	}
}

func dataSourceKubernetesClusterRead(d *pluginsdk.ResourceData, meta any) error {
	client := containersclient.From(meta).KubernetesClustersClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := commonids.NewKubernetesClusterID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))
	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	userCredentialsResp, err := client.ListClusterUserCredentials(ctx, id, managedclusters.ListClusterUserCredentialsOperationOptions{})
	// only raise the error if it's not a limited permissions error, since this is the Data Source
	if err != nil && !response.WasStatusCode(userCredentialsResp.HttpResponse, http.StatusForbidden) {
		return fmt.Errorf("retrieving User Credentials for %s: %+v", id, err)
	}

	if model := resp.Model; model != nil {
		if resp.Model.Sku == nil || resp.Model.Sku.Name == nil {
			return fmt.Errorf("retrieving %s: SKU information is missing", d.Id())
		}

		if pointer.From(resp.Model.Sku.Name) == managedclusters.ManagedClusterSKUNameAutomatic {
			return fmt.Errorf("retrieving %s: azurerm_kubernetes_cluster datasource does not support SKU `Automatic`", d.Id())
		}
	}

	d.SetId(id.ID())
	if model := resp.Model; model != nil {
		d.Set("name", id.ManagedClusterName)
		d.Set("resource_group_name", id.ResourceGroupName)
		d.Set("location", location.Normalize(model.Location))

		if props := model.Properties; props != nil {
			d.Set("dns_prefix", pointer.From(props.DnsPrefix))
			d.Set("fqdn", pointer.From(props.Fqdn))
			d.Set("disk_encryption_set_id", pointer.From(props.DiskEncryptionSetID))
			d.Set("private_fqdn", pointer.From(props.PrivateFQDN))
			d.Set("kubernetes_version", pointer.From(props.KubernetesVersion))
			d.Set("current_kubernetes_version", pointer.From(props.CurrentKubernetesVersion))

			nodeResourceGroup := ""
			if v := props.NodeResourceGroup; v != nil {
				nodeResourceGroup = *props.NodeResourceGroup
			}
			d.Set("node_resource_group", nodeResourceGroup)

			nodeResourceGroupId := commonids.NewResourceGroupID(id.SubscriptionId, nodeResourceGroup)
			d.Set("node_resource_group_id", nodeResourceGroupId.ID())

			if accessProfile := props.ApiServerAccessProfile; accessProfile != nil {
				if err := d.Set("api_server_authorized_ip_ranges", pluginsdk.FlattenSlice(accessProfile.AuthorizedIPRanges)); err != nil {
					return fmt.Errorf("setting `api_server_authorized_ip_ranges`: %+v", err)
				}

				d.Set("private_cluster_enabled", accessProfile.EnablePrivateCluster)
			}

			if addonProfiles := props.AddonProfiles; addonProfiles != nil {
				addOns := flattenKubernetesClusterDataSourceAddOns(*addonProfiles)
				d.Set("aci_connector_linux", addOns["aci_connector_linux"])
				d.Set("azure_policy_enabled", addOns["azure_policy_enabled"].(bool))
				d.Set("http_application_routing_enabled", addOns["http_application_routing_enabled"].(bool))
				d.Set("http_application_routing_zone_name", addOns["http_application_routing_zone_name"])
				d.Set("oms_agent", addOns["oms_agent"])
				d.Set("ingress_application_gateway", addOns["ingress_application_gateway"])
				d.Set("open_service_mesh_enabled", addOns["open_service_mesh_enabled"].(bool))
				d.Set("key_vault_secrets_provider", addOns["key_vault_secrets_provider"])
			}

			if err := d.Set("agent_pool_profile", flattenKubernetesClusterDataSourceAgentPoolProfiles(props.AgentPoolProfiles)); err != nil {
				return fmt.Errorf("setting `agent_pool_profile`: %+v", err)
			}

			bootstrapProfile, err := flattenBootstrapProfile(props.BootstrapProfile)
			if err != nil {
				return fmt.Errorf("flattening `bootstrap_profile`: %+v", err)
			}
			if err := d.Set("bootstrap_profile", bootstrapProfile); err != nil {
				return fmt.Errorf("setting `bootstrap_profile`: %+v", err)
			}

			if err := d.Set("key_management_service", flattenKubernetesClusterDataSourceKeyVaultKms(props.SecurityProfile)); err != nil {
				return fmt.Errorf("setting `key_management_service`: %+v", err)
			}

			if err := d.Set("workload_autoscaler_profile", flattenKubernetesClusterWorkloadAutoscalerProfile(props.WorkloadAutoScalerProfile)); err != nil {
				return fmt.Errorf("setting `workload_autoscaler_profile`: %+v", err)
			}

			workloadIdentityEnabled := false
			if props.SecurityProfile != nil && props.SecurityProfile.WorkloadIdentity != nil {
				workloadIdentityEnabled = pointer.From(props.SecurityProfile.WorkloadIdentity.Enabled)
			}
			d.Set("workload_identity_enabled", workloadIdentityEnabled)

			if err := d.Set("service_mesh_profile", flattenKubernetesClusterAzureServiceMeshProfile(props.ServiceMeshProfile)); err != nil {
				return fmt.Errorf("setting `service_mesh_profile`: %+v", err)
			}

			kubeletIdentity, err := flattenKubernetesClusterDataSourceIdentityProfile(props.IdentityProfile)
			if err != nil {
				return err
			}
			if err := d.Set("kubelet_identity", kubeletIdentity); err != nil {
				return fmt.Errorf("setting `kubelet_identity`: %+v", err)
			}

			if err := d.Set("linux_profile", flattenKubernetesClusterDataSourceLinuxProfile(props.LinuxProfile)); err != nil {
				return fmt.Errorf("setting `linux_profile`: %+v", err)
			}

			if err := d.Set("windows_profile", flattenKubernetesClusterDataSourceWindowsProfile(props.WindowsProfile)); err != nil {
				return fmt.Errorf("setting `windows_profile`: %+v", err)
			}

			if err := d.Set("network_profile", flattenKubernetesClusterDataSourceNetworkProfile(props.NetworkProfile)); err != nil {
				return fmt.Errorf("setting `network_profile`: %+v", err)
			}

			oidcIssuerEnabled := false
			oidcIssuerUrl := ""
			if props.OidcIssuerProfile != nil {
				if props.OidcIssuerProfile.Enabled != nil {
					oidcIssuerEnabled = *props.OidcIssuerProfile.Enabled
				}
				if props.OidcIssuerProfile.IssuerURL != nil {
					oidcIssuerUrl = *props.OidcIssuerProfile.IssuerURL
				}
			}

			if err := d.Set("oidc_issuer_enabled", oidcIssuerEnabled); err != nil {
				return fmt.Errorf("setting `oidc_issuer_enabled`: %+v", err)
			}
			if err := d.Set("oidc_issuer_url", oidcIssuerUrl); err != nil {
				return fmt.Errorf("setting `oidc_issuer_url`: %+v", err)
			}

			if err := d.Set("storage_profile", flattenKubernetesClusterDataSourceStorageProfile(props.StorageProfile)); err != nil {
				return fmt.Errorf("setting `storage_profile`: %+v", err)
			}

			rbacEnabled := true
			if props.EnableRBAC != nil {
				rbacEnabled = *props.EnableRBAC
			}
			d.Set("role_based_access_control_enabled", rbacEnabled)

			if err := d.Set("microsoft_defender", flattenKubernetesClusterDataSourceMicrosoftDefender(props.SecurityProfile)); err != nil {
				return fmt.Errorf("setting `microsoft_defender`: %+v", err)
			}

			if err := d.Set("azure_active_directory_role_based_access_control", flattenKubernetesClusterDataSourceAzureActiveDirectoryRoleBasedAccessControl(props)); err != nil {
				return fmt.Errorf("setting `azure_active_directory_role_based_access_control`: %+v", err)
			}

			if err := d.Set("service_principal", flattenKubernetesClusterDataSourceServicePrincipalProfile(props.ServicePrincipalProfile)); err != nil {
				return fmt.Errorf("setting `service_principal`: %+v", err)
			}

			// adminProfile is only available for RBAC enabled clusters with AAD and without local accounts disabled
			adminKubeConfig := make([]any, 0)
			var adminKubeConfigRaw *string
			if props.AadProfile != nil && (props.DisableLocalAccounts == nil || !*props.DisableLocalAccounts) {
				adminCredentialsResp, err := client.ListClusterAdminCredentials(ctx, id, managedclusters.ListClusterAdminCredentialsOperationOptions{})
				// only raise the error if it's not a limited permissions error, since this is the Data Source
				if err != nil && !response.WasStatusCode(adminCredentialsResp.HttpResponse, http.StatusForbidden) {
					return fmt.Errorf("retrieving Admin Credentials for %s: %+v", id, err)
				}

				adminKubeConfigRaw, adminKubeConfig = flattenKubernetesClusterCredentials(adminCredentialsResp.Model, "clusterAdmin")
			}
			d.Set("kube_admin_config_raw", adminKubeConfigRaw)
			if err := d.Set("kube_admin_config", adminKubeConfig); err != nil {
				return fmt.Errorf("setting `kube_admin_config`: %+v", err)
			}
		}

		identity, err := flattenClusterDataSourceIdentity(model.Identity)
		if err != nil {
			return fmt.Errorf("setting `identity`: %+v", err)
		}

		if err := d.Set("identity", identity); err != nil {
			return fmt.Errorf("setting `identity`: %+v", err)
		}

		kubeConfigRaw, kubeConfig := flattenKubernetesClusterCredentials(userCredentialsResp.Model, "clusterUser")
		d.Set("kube_config_raw", kubeConfigRaw)
		if err := d.Set("kube_config", kubeConfig); err != nil {
			return fmt.Errorf("setting `kube_config`: %+v", err)
		}

		d.Set("tags", tags.Flatten(model.Tags))
	}

	return nil
}

func flattenKubernetesClusterDataSourceKeyVaultKms(input *managedclusters.ManagedClusterSecurityProfile) []any {
	azureKeyVaultKms := make([]any, 0)

	if input != nil && input.AzureKeyVaultKms != nil && input.AzureKeyVaultKms.Enabled != nil && *input.AzureKeyVaultKms.Enabled {
		keyId := pointer.From(input.AzureKeyVaultKms.KeyId)

		networkAccess := ""
		if v := input.AzureKeyVaultKms.KeyVaultNetworkAccess; v != nil {
			networkAccess = string(*v)
		}

		azureKeyVaultKms = append(azureKeyVaultKms, map[string]any{
			"key_vault_key_id":         keyId,
			"key_vault_network_access": networkAccess,
		})
	}

	return azureKeyVaultKms
}

func flattenKubernetesClusterDataSourceStorageProfile(input *managedclusters.ManagedClusterStorageProfile) []any {
	storageProfile := make([]any, 0)

	if input != nil {
		blobEnabled := false
		if input.BlobCSIDriver != nil && input.BlobCSIDriver.Enabled != nil {
			blobEnabled = *input.BlobCSIDriver.Enabled
		}

		diskEnabled := true
		if input.DiskCSIDriver != nil && input.DiskCSIDriver.Enabled != nil {
			diskEnabled = *input.DiskCSIDriver.Enabled
		}

		fileEnabled := true
		if input.FileCSIDriver != nil && input.FileCSIDriver.Enabled != nil {
			fileEnabled = *input.FileCSIDriver.Enabled
		}

		snapshotController := true
		if input.SnapshotController != nil && input.SnapshotController.Enabled != nil {
			snapshotController = *input.SnapshotController.Enabled
		}

		storageProfile = append(storageProfile, map[string]any{
			"blob_driver_enabled":         blobEnabled,
			"disk_driver_enabled":         diskEnabled,
			"file_driver_enabled":         fileEnabled,
			"snapshot_controller_enabled": snapshotController,
		})
	}

	return storageProfile
}

func flattenKubernetesClusterCredentials(model *managedclusters.CredentialResults, configName string) (*string, []any) {
	if model == nil || model.Kubeconfigs == nil || len(*model.Kubeconfigs) < 1 {
		return nil, []any{}
	}

	for _, c := range *model.Kubeconfigs {
		if c.Name == nil || *c.Name != configName {
			continue
		}
		if kubeConfigRaw := c.Value; kubeConfigRaw != nil {
			rawConfig := *kubeConfigRaw
			if helpers.Base64IsEncoded(*kubeConfigRaw) {
				rawConfig = helpers.Base64Decode(*kubeConfigRaw)
			}

			var flattenedKubeConfig []any

			if strings.Contains(rawConfig, "apiserver-id:") || strings.Contains(rawConfig, "exec") {
				kubeConfigAAD, err := kubernetes.ParseKubeConfigAAD(rawConfig)
				if err != nil {
					return pointer.To(rawConfig), []any{}
				}

				flattenedKubeConfig = flattenKubernetesClusterDataSourceKubeConfigAAD(*kubeConfigAAD)
			} else {
				kubeConfig, err := kubernetes.ParseKubeConfig(rawConfig)
				if err != nil {
					return pointer.To(rawConfig), []any{}
				}

				flattenedKubeConfig = flattenKubernetesClusterDataSourceKubeConfig(*kubeConfig)
			}

			return pointer.To(rawConfig), flattenedKubeConfig
		}
	}

	return nil, []any{}
}

func flattenKubernetesClusterDataSourceAddOns(profile map[string]managedclusters.ManagedClusterAddonProfile) map[string]any {
	aciConnectors := make([]any, 0)
	aciConnector := kubernetesAddonProfileLocate(profile, aciConnectorKey)
	if enabled := aciConnector.Enabled; enabled {
		subnetName := ""
		if v := aciConnector.Config; v != nil && (*v)["SubnetName"] != "" {
			subnetName = (*v)["SubnetName"]
		}

		aciConnectors = append(aciConnectors, map[string]any{
			"subnet_name": subnetName,
		})
	}

	azurePolicyEnabled := false
	azurePolicy := kubernetesAddonProfileLocate(profile, azurePolicyKey)
	if enabledVal := azurePolicy.Enabled; enabledVal {
		azurePolicyEnabled = enabledVal
	}

	httpApplicationRoutingEnabled := false
	httpApplicationRoutingZone := ""
	httpApplicationRouting := kubernetesAddonProfileLocate(profile, httpApplicationRoutingKey)
	if enabledVal := httpApplicationRouting.Enabled; enabledVal {
		httpApplicationRoutingEnabled = enabledVal
	}

	if v := kubernetesAddonProfilelocateInConfig(httpApplicationRouting.Config, "HTTPApplicationRoutingZoneName"); v != "" {
		httpApplicationRoutingZone = v
	}

	omsAgents := make([]any, 0)
	omsAgent := kubernetesAddonProfileLocate(profile, omsAgentKey)
	if enabled := omsAgent.Enabled; enabled {
		workspaceID := ""
		useAADAuth := false
		retinaFlowLogsEnabled := false

		if v := kubernetesAddonProfilelocateInConfig(omsAgent.Config, "logAnalyticsWorkspaceResourceID"); v != "" {
			if lawid, err := workspaces.ParseWorkspaceID(v); err == nil {
				workspaceID = lawid.ID()
			}
		}

		if v := kubernetesAddonProfilelocateInConfig(omsAgent.Config, "useAADAuth"); v != "false" && v != "" {
			useAADAuth = true
		}

		if v := kubernetesAddonProfilelocateInConfig(omsAgent.Config, "enableRetinaNetworkFlags"); v == "true" {
			retinaFlowLogsEnabled = true
		}

		omsAgentIdentity := flattenKubernetesClusterAddOnIdentityProfile(omsAgent.Identity)

		omsAgents = append(omsAgents, map[string]any{
			"log_analytics_workspace_id":      workspaceID,
			"msi_auth_for_monitoring_enabled": useAADAuth,
			"retina_flow_logs_enabled":        retinaFlowLogsEnabled,
			"oms_agent_identity":              omsAgentIdentity,
		})
	}

	ingressApplicationGateways := make([]any, 0)
	ingressApplicationGateway := kubernetesAddonProfileLocate(profile, ingressApplicationGatewayKey)
	if enabled := ingressApplicationGateway.Enabled; enabled {
		gatewayId := ""
		if v := kubernetesAddonProfilelocateInConfig(ingressApplicationGateway.Config, "applicationGatewayId"); v != "" {
			gatewayId = v
		}

		gatewayName := ""
		if v := kubernetesAddonProfilelocateInConfig(ingressApplicationGateway.Config, "applicationGatewayName"); v != "" {
			gatewayName = v
		}

		effectiveGatewayId := ""
		if v := kubernetesAddonProfilelocateInConfig(ingressApplicationGateway.Config, "effectiveApplicationGatewayId"); v != "" {
			effectiveGatewayId = v
		}

		subnetCIDR := ""
		if v := kubernetesAddonProfilelocateInConfig(ingressApplicationGateway.Config, "subnetCIDR"); v != "" {
			subnetCIDR = v
		}

		subnetId := ""
		if v := kubernetesAddonProfilelocateInConfig(ingressApplicationGateway.Config, "subnetId"); v != "" {
			subnetId = v
		}

		ingressApplicationGatewayIdentity := flattenKubernetesClusterAddOnIdentityProfile(ingressApplicationGateway.Identity)

		ingressApplicationGateways = append(ingressApplicationGateways, map[string]any{
			"gateway_id":                           gatewayId,
			"gateway_name":                         gatewayName,
			"effective_gateway_id":                 effectiveGatewayId,
			"subnet_cidr":                          subnetCIDR,
			"subnet_id":                            subnetId,
			"ingress_application_gateway_identity": ingressApplicationGatewayIdentity,
		})
	}

	openServiceMeshEnabled := false
	openServiceMesh := kubernetesAddonProfileLocate(profile, openServiceMeshKey)
	if enabledVal := openServiceMesh.Enabled; enabledVal {
		openServiceMeshEnabled = enabledVal
	}

	azureKeyVaultSecretsProviders := make([]any, 0)
	azureKeyVaultSecretsProvider := kubernetesAddonProfileLocate(profile, azureKeyvaultSecretsProviderKey)
	if enabled := azureKeyVaultSecretsProvider.Enabled; enabled {
		enableSecretRotation := false
		if v := kubernetesAddonProfilelocateInConfig(azureKeyVaultSecretsProvider.Config, "enableSecretRotation"); v != "false" {
			enableSecretRotation = true
		}

		rotationPollInterval := ""
		if v := kubernetesAddonProfilelocateInConfig(azureKeyVaultSecretsProvider.Config, "rotationPollInterval"); v != "" {
			rotationPollInterval = v
		}

		azureKeyvaultSecretsProviderIdentity := flattenKubernetesClusterAddOnIdentityProfile(azureKeyVaultSecretsProvider.Identity)

		azureKeyVaultSecretsProviders = append(azureKeyVaultSecretsProviders, map[string]any{
			"secret_rotation_enabled":  enableSecretRotation,
			"secret_rotation_interval": rotationPollInterval,
			"secret_identity":          azureKeyvaultSecretsProviderIdentity,
		})
	}

	return map[string]any{
		"aci_connector_linux":                aciConnectors,
		"azure_policy_enabled":               azurePolicyEnabled,
		"http_application_routing_enabled":   httpApplicationRoutingEnabled,
		"http_application_routing_zone_name": httpApplicationRoutingZone,
		"oms_agent":                          omsAgents,
		"ingress_application_gateway":        ingressApplicationGateways,
		"open_service_mesh_enabled":          openServiceMeshEnabled,
		"key_vault_secrets_provider":         azureKeyVaultSecretsProviders,
	}
}

func flattenKubernetesClusterDataSourceAgentPoolProfiles(input *[]managedclusters.ManagedClusterAgentPoolProfile) []any {
	agentPoolProfiles := make([]any, 0)

	if input == nil {
		return agentPoolProfiles
	}

	for _, profile := range *input {
		nodeLabels := make(map[string]string)
		if profile.NodeLabels != nil {
			for k, v := range *profile.NodeLabels {
				if v == "" {
					continue
				}

				nodeLabels[k] = v
			}
		}

		agentPoolProfiles = append(agentPoolProfiles, map[string]any{
			"count":                    int(pointer.From(profile.Count)),
			"auto_scaling_enabled":     pointer.From(profile.EnableAutoScaling),
			"node_public_ip_enabled":   pointer.From(profile.EnableNodePublicIP),
			"max_count":                int(pointer.From(profile.MaxCount)),
			"max_pods":                 pointer.From(profile.MaxPods),
			"min_count":                int(pointer.From(profile.MinCount)),
			"name":                     profile.Name,
			"node_labels":              nodeLabels,
			"node_public_ip_prefix_id": profile.NodePublicIPPrefixID,
			"node_taints":              pointer.From(profile.NodeTaints),
			"orchestrator_version":     pointer.From(profile.OrchestratorVersion),
			"os_disk_size_gb":          int(pointer.From(profile.OsDiskSizeGB)),
			"os_type":                  pointer.FromEnum(profile.OsType),
			"tags":                     tags.Flatten(profile.Tags),
			"type":                     pointer.FromEnum(profile.Type),
			"upgrade_settings":         flattenKubernetesClusterDataSourceUpgradeSettings(profile.UpgradeSettings),
			"vm_size":                  profile.VMSize,
			"vnet_subnet_id":           pointer.From(profile.VnetSubnetID),
			"zones":                    zones.FlattenUntyped(profile.AvailabilityZones),
		})
	}

	return agentPoolProfiles
}

func flattenKubernetesClusterDataSourceAzureActiveDirectoryRoleBasedAccessControl(input *managedclusters.ManagedClusterProperties) []any {
	results := make([]any, 0)
	if profile := input.AadProfile; profile != nil {
		adminGroupObjectIds := pluginsdk.FlattenSlice(profile.AdminGroupObjectIDs)

		azureRbacEnabled := pointer.From(profile.EnableAzureRBAC)

		tenantId := pointer.From(profile.TenantID)

		result := map[string]any{
			"admin_group_object_ids": adminGroupObjectIds,
			"tenant_id":              tenantId,
			"azure_rbac_enabled":     azureRbacEnabled,
		}

		results = append(results, result)
	}

	return results
}

func flattenKubernetesClusterDataSourceIdentityProfile(profile *map[string]managedclusters.UserAssignedIdentity) ([]any, error) {
	if profile == nil || *profile == nil {
		return []any{}, nil
	}

	kubeletIdentity := make([]any, 0)
	kubeletidentity := (*profile)["kubeletidentity"]
	clientId := pointer.From(kubeletidentity.ClientId)

	objectId := pointer.From(kubeletidentity.ObjectId)

	userAssignedIdentityId := ""
	if resourceid := kubeletidentity.ResourceId; resourceid != nil {
		parsedId, err := commonids.ParseUserAssignedIdentityIDInsensitively(*resourceid)
		if err != nil {
			return nil, err
		}
		userAssignedIdentityId = parsedId.ID()
	}

	kubeletIdentity = append(kubeletIdentity, map[string]any{
		"client_id":                 clientId,
		"object_id":                 objectId,
		"user_assigned_identity_id": userAssignedIdentityId,
	})

	return kubeletIdentity, nil
}

func flattenKubernetesClusterDataSourceLinuxProfile(input *managedclusters.ContainerServiceLinuxProfile) []any {
	values := make(map[string]any)
	sshKeys := make([]any, 0)

	if profile := input; profile != nil {
		if username := profile.AdminUsername; username != "" {
			values["admin_username"] = username
		}

		ssh := profile.Ssh
		if keys := ssh.PublicKeys; keys != nil {
			for _, sshKey := range keys {
				if keyData := sshKey.KeyData; keyData != "" {
					outputs := make(map[string]any)
					outputs["key_data"] = keyData
					sshKeys = append(sshKeys, outputs)
				}
			}
		}
	}

	values["ssh_key"] = sshKeys

	return []any{values}
}

func flattenKubernetesClusterDataSourceWindowsProfile(input *managedclusters.ManagedClusterWindowsProfile) []any {
	if input == nil {
		return []any{}
	}
	values := make(map[string]any)

	if username := input.AdminUsername; username != "" {
		values["admin_username"] = username
	}

	return []any{values}
}

func flattenKubernetesClusterDataSourceNetworkProfile(profile *managedclusters.ContainerServiceNetworkProfile) []any {
	values := make(map[string]any)

	values["network_plugin"] = profile.NetworkPlugin

	if profile.NetworkPolicy != nil {
		values["network_policy"] = string(*profile.NetworkPolicy)
	}

	if profile.ServiceCidr != nil {
		values["service_cidr"] = *profile.ServiceCidr
	}

	if profile.DnsServiceIP != nil {
		values["dns_service_ip"] = *profile.DnsServiceIP
	}

	if profile.PodCidr != nil {
		values["pod_cidr"] = *profile.PodCidr
	}

	if profile.LoadBalancerSku != nil {
		values["load_balancer_sku"] = string(*profile.LoadBalancerSku)
	}

	values["outbound_type"] = pointer.From(profile.OutboundType)

	return []any{values}
}

func flattenKubernetesClusterDataSourceServicePrincipalProfile(profile *managedclusters.ManagedClusterServicePrincipalProfile) []any {
	if profile == nil {
		return []any{}
	}

	values := make(map[string]any)

	if clientID := profile.ClientId; clientID != "" {
		values["client_id"] = clientID
	}

	return []any{values}
}

func flattenKubernetesClusterDataSourceKubeConfig(config kubernetes.KubeConfig) []any {
	values := make(map[string]any)

	cluster := config.Clusters[0].Cluster
	user := config.Users[0].User

	values["host"] = cluster.Server
	values["username"] = config.Users[0].Name
	values["password"] = user.Token
	values["client_certificate"] = user.ClientCertificateData
	values["client_key"] = user.ClientKeyData
	values["cluster_ca_certificate"] = cluster.ClusterAuthorityData

	return []any{values}
}

func flattenKubernetesClusterDataSourceKubeConfigAAD(config kubernetes.KubeConfigAAD) []any {
	values := make(map[string]any)

	cluster := config.Clusters[0].Cluster

	values["host"] = cluster.Server
	values["username"] = config.Users[0].Name

	values["password"] = ""
	values["client_certificate"] = ""
	values["client_key"] = ""

	values["cluster_ca_certificate"] = cluster.ClusterAuthorityData

	return []any{values}
}

func flattenClusterDataSourceIdentity(input *identity.SystemOrUserAssignedMap) (*[]any, error) {
	return identity.FlattenSystemOrUserAssignedMap(input)
}

func flattenKubernetesClusterDataSourceMicrosoftDefender(input *managedclusters.ManagedClusterSecurityProfile) []any {
	if input == nil || input.Defender == nil || input.Defender.SecurityMonitoring == nil || (input.Defender.SecurityMonitoring.Enabled != nil && !*input.Defender.SecurityMonitoring.Enabled) {
		return []any{}
	}

	return []any{
		map[string]any{
			"log_analytics_workspace_id": pointer.From(input.Defender.LogAnalyticsWorkspaceResourceId),
		},
	}
}

func flattenKubernetesClusterDataSourceUpgradeSettings(input *managedclusters.AgentPoolUpgradeSettings) []any {
	if input == nil {
		return []any{}
	}

	values := make(map[string]any)

	if input.MaxSurge != nil {
		values["max_surge"] = *input.MaxSurge
	}

	if input.MaxUnavailable != nil {
		values["max_unavailable"] = *input.MaxUnavailable
	}

	if input.DrainTimeoutInMinutes != nil {
		values["drain_timeout_in_minutes"] = *input.DrainTimeoutInMinutes
	}

	if input.NodeSoakDurationInMinutes != nil {
		values["node_soak_duration_in_minutes"] = *input.NodeSoakDurationInMinutes
	}

	if input.UndrainableNodeBehavior != nil {
		values["undrainable_node_behavior"] = string(*input.UndrainableNodeBehavior)
	}

	return []any{values}
}
