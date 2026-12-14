// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_cluster

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/networksecuritygroups"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/hcpopenshiftclusters"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (r Resource) CustomizeDiff() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			diff := metadata.ResourceDiff
			identityTypePath := "identity.0.type"
			if diff.NewValueKnown(identityTypePath) && diff.Get(identityTypePath).(string) != string(identity.TypeUserAssigned) {
				return fmt.Errorf("`%s` must be `UserAssigned`", identityTypePath)
			}

			modePath := "etcd.0.data_encryption.0.key_management_mode"
			customerManagedPath := "etcd.0.data_encryption.0.customer_managed"

			if !diff.NewValueKnown(modePath) || !diff.NewValueKnown(customerManagedPath) {
				return nil
			}

			mode := diff.Get(modePath).(string)
			customerManaged := diff.Get(customerManagedPath).([]any)
			isCustomerManaged := mode == string(hcpopenshiftclusters.EtcdDataEncryptionKeyManagementModeTypeCustomerManaged)

			if isCustomerManaged && len(customerManaged) == 0 {
				return fmt.Errorf("`%s` is required when `%s` is `CustomerManaged`", customerManagedPath, modePath)
			}
			if !isCustomerManaged && len(customerManaged) > 0 {
				return fmt.Errorf("`%s` must not be set unless `%s` is `CustomerManaged`", customerManagedPath, modePath)
			}

			encryptionTypePath := customerManagedPath + ".0.encryption_type"
			keyManagementServicePath := customerManagedPath + ".0.key_management_service"
			if len(customerManaged) > 0 && diff.NewValueKnown(encryptionTypePath) && diff.NewValueKnown(keyManagementServicePath) {
				encryptionType := diff.Get(encryptionTypePath).(string)
				keyManagementService := diff.Get(keyManagementServicePath).([]any)
				if encryptionType == string(hcpopenshiftclusters.CustomerManagedEncryptionTypeKMS) && len(keyManagementService) == 0 {
					return fmt.Errorf("`%s` is required when `%s` is `KMS`", keyManagementServicePath, encryptionTypePath)
				}
			}

			return nil
		},
	}
}

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name of the Azure Red Hat OpenShift with Hosted Control Planes Cluster to create. Must be between 1 and 54 characters, begin with a letter, end with a letter or number, and contain only letters, numbers and hyphens.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringMatch(
				regexp.MustCompile(`^[a-zA-Z]([-a-zA-Z0-9]{0,52}[a-zA-Z0-9])?$`),
				"must begin with a letter, end with a letter or number, contain only letters, numbers and hyphens, and be between 1 and 54 characters in length",
			),
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"location": commonschema.Location(),

		"autoscaling": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"max_node_provision_time_seconds": {
						Description:  "The maximum time to wait for node provisioning before considering the provisioning to be unsuccessful.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      900,
						ValidateFunc: validation.IntAtLeast(0),
					},
					"max_nodes_total": {
						Description:  "The maximum allowable number of nodes. The autoscaler will not grow the cluster beyond this number.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      0,
						ValidateFunc: validation.IntAtLeast(0),
					},
					"max_pod_grace_period_seconds": {
						Description:  "The maximum amount of time in seconds to wait for graceful pod termination before scaling down a NodePool.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      600,
						ValidateFunc: validation.IntAtLeast(0),
					},
					"pod_priority_threshold": {
						Description: "Enables users to schedule \"best-effort\" pods, which shouldn't trigger autoscaler actions, but only run when there are spare resources available.",
						Type:        pluginsdk.TypeInt,
						Optional:    true,
						Default:     -10,
					},
				},
			},
		},

		"cluster_image_registry": {
			Type:     pluginsdk.TypeList,
			Required: true,
			ForceNew: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"state": {
						Description:  "The desired ImageStream-backed cluster image registry installation mode. Possible values are `Enabled` and `Disabled`. `Enabled` means the ImageStream-backed image registry will be run as pods on worker nodes in the cluster. `Disabled` means the ImageStream-backed image registry will not be present in the cluster.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      string(hcpopenshiftclusters.ClusterImageRegistryStateEnabled),
						ValidateFunc: validation.StringInSlice(hcpopenshiftclusters.PossibleValuesForClusterImageRegistryState(), false),
					},
				},
			},
		},

		"etcd": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"data_encryption": {
						Type:     pluginsdk.TypeList,
						Required: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"key_management_mode": {
									Description:  "Specifies the key management strategy used for the encryption key that encrypts the ETCD data.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ForceNew:     true,
									ValidateFunc: validation.StringInSlice(hcpopenshiftclusters.PossibleValuesForEtcdDataEncryptionKeyManagementModeType(), false),
								},
								"customer_managed": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									MaxItems: 1,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"encryption_type": {
												Description:  "The encryption type used.",
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ForceNew:     true,
												Default:      string(hcpopenshiftclusters.CustomerManagedEncryptionTypeKMS),
												ValidateFunc: validation.StringInSlice(hcpopenshiftclusters.PossibleValuesForCustomerManagedEncryptionType(), false),
											},
											"key_management_service": {
												Type:     pluginsdk.TypeList,
												Optional: true,
												MaxItems: 1,
												Elem: &pluginsdk.Resource{
													Schema: map[string]*pluginsdk.Schema{
														"active_key": {
															Type:     pluginsdk.TypeList,
															Required: true,
															MaxItems: 1,
															Elem: &pluginsdk.Resource{
																Schema: map[string]*pluginsdk.Schema{
																	"name": {
																		Description:  "The name of the keyvault key used for encryption/decryption.",
																		Type:         pluginsdk.TypeString,
																		Required:     true,
																		ForceNew:     true,
																		ValidateFunc: validation.StringLenBetween(1, 255),
																	},
																	"version": {
																		Description:  "The version of the key to use.",
																		Type:         pluginsdk.TypeString,
																		Required:     true,
																		ValidateFunc: validation.StringLenBetween(1, 255),
																	},
																},
															},
														},
														"vault_name": {
															Description:  "The name of the keyvault that contains the secret.",
															Type:         pluginsdk.TypeString,
															Required:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringLenBetween(1, 255),
														},
														"visibility": {
															Description:  "The visibility of the keyvault that contains the secret.",
															Type:         pluginsdk.TypeString,
															Required:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringInSlice(hcpopenshiftclusters.PossibleValuesForKeyVaultVisibility(), false),
														},
														"key_vault_type": {
															Description:  "The type of keyvault used for KMS encryption.",
															Type:         pluginsdk.TypeString,
															Optional:     true,
															ForceNew:     true,
															Default:      string(hcpopenshiftclusters.KmsKeyVaultTypeKeyVault),
															ValidateFunc: validation.StringInSlice(hcpopenshiftclusters.PossibleValuesForKmsKeyVaultType(), false),
														},
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},

		"identity": commonschema.SystemAssignedUserAssignedIdentityRequired(),

		"ingress": {
			Type:     pluginsdk.TypeList,
			Required: true,
			ForceNew: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"type": {
						Description:  "The type of the default cluster ingress.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      hcpopenshiftclusters.IngressTypePublic,
						ValidateFunc: validation.StringInSlice(hcpopenshiftclusters.PossibleValuesForIngressType(), false),
					},
				},
			},
		},

		"platform": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"network_security_group_id": {
						Description:  "The Azure resource ID of the NSG (network security group) attached to the cluster subnet. Note that this NSG must not be reused for other ARO HCP clusters.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ForceNew:     true,
						ValidateFunc: networksecuritygroups.ValidateNetworkSecurityGroupID,
					},
					"operators_authentication": {
						Type:     pluginsdk.TypeList,
						Required: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"user_assigned_identities": {
									Type:     pluginsdk.TypeList,
									Required: true,
									MaxItems: 1,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"control_plane_operators": {
												Description: "A mapping of operator names to the Azure User-Assigned Managed Identity resource IDs leveraged for the Control Plane operators of the cluster. The set of required managed identities is dependent on the cluster's OpenShift version.",
												Type:        pluginsdk.TypeMap,
												Required:    true,
												Elem: &pluginsdk.Schema{
													Type:         pluginsdk.TypeString,
													ValidateFunc: commonids.ValidateUserAssignedIdentityID,
												},
											},
											"data_plane_operators": {
												Description: "A mapping of operator names to the Azure User-Assigned Managed Identity resource IDs leveraged for the Data Plane operators of the cluster. The set of required managed identities is dependent on the cluster's OpenShift version.",
												Type:        pluginsdk.TypeMap,
												Required:    true,
												Elem: &pluginsdk.Schema{
													Type:         pluginsdk.TypeString,
													ValidateFunc: commonids.ValidateUserAssignedIdentityID,
												},
											},
											"service_user_assigned_identity_id": {
												Description:  "The Azure resource ID of an Azure User-Assigned Managed Identity whose purpose is to perform service level actions.",
												Type:         pluginsdk.TypeString,
												Required:     true,
												ValidateFunc: commonids.ValidateUserAssignedIdentityID,
											},
										},
									},
								},
							},
						},
					},
					"subnet_id": {
						Description:  "The Azure resource ID of the worker subnet. Note that this subnet must not be reused for other ARO HCP clusters.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ForceNew:     true,
						ValidateFunc: commonids.ValidateSubnetID,
					},
					"vnet_integration_subnet_id": {
						Description:  "The Azure resource ID of a subnet that enables direct, private network connectivity between the hosted control plane and your cluster's nodes. This subnet must be dedicated to ARO HCP and cannot be shared with the cluster subnet or any node pool subnets.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ForceNew:     true,
						ValidateFunc: commonids.ValidateSubnetID,
					},
					"container_registry": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"user_assigned_identity_id": {
									Description:  "The Azure resource ID of the user-assigned managed identity used for container registry image pulls.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: commonids.ValidateUserAssignedIdentityID,
								},
							},
						},
					},
					"managed_resource_group_name": {
						Description: "The name of the resource group to put cluster resources in. If not specified then a unique name is generated from the pattern `aro-hcp-<clusterName>-<UUID>`, where `clusterName` means the `hcpOpenShiftClusters` resource name (up to 45 characters) followed by a 16-byte universally unique identifier per RFC 4122.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						// NOTE: O+C - If this field is omitted, Azure returns a randomly generated value.
						Computed:     true,
						ForceNew:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"outbound_type": {
						Description:  "The core outbound configuration.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ForceNew:     true,
						Default:      string(hcpopenshiftclusters.OutboundTypeLoadBalancer),
						ValidateFunc: validation.StringInSlice(hcpopenshiftclusters.PossibleValuesForOutboundType(), false),
					},
					"issuer_url": {
						Description: "The OIDC issuer URL of the cluster.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"version": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"id": {
						Description: "The desired X.Y version of the cluster control plane.",
						Type:        pluginsdk.TypeString,
						Required:    true,
						ValidateFunc: validation.StringMatch(
							regexp.MustCompile(`^\d+\.\d+$`),
							"must be in the format `X.Y` (for example, `4.20`)",
						),
					},
					"channel_group": {
						Description: "The name of the set to which this version belongs. Each version belongs to only a single set.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						Default:     "stable",
						ValidateFunc: validation.StringInSlice([]string{
							"nightly",
							"candidate",
							"fast",
							"stable",
						}, false),
					},
				},
			},
		},

		"api": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			// NOTE: O+C - If this block is omitted, Azure returns the default visibility setting along with the computed URL.
			Computed: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"authorized_cidrs": {
						Description: "The list of authorized IPv4 CIDR blocks allowed to access the API server.",
						Type:        pluginsdk.TypeSet,
						Optional:    true,
						MinItems:    1,
						MaxItems:    500,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validation.IsCIDRIPv4,
						},
					},
					"visibility": {
						Description:  "The internet visibility of the OpenShift API server.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ForceNew:     true,
						Default:      hcpopenshiftclusters.VisibilityPublic,
						ValidateFunc: validation.StringInSlice(hcpopenshiftclusters.PossibleValuesForVisibility(), false),
					},
					"url": {
						Description: "The URL endpoint of the OpenShift API server.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"crypto_restrictions": {
			Description: "Cryptographic restrictions for kernel and userspace libraries.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringInSlice([]string{
				string(hcpopenshiftclusters.CryptoRestrictionsFIPS),
			}, false),
		},

		"dns": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			// NOTE: O+C - If this block is omitted, Azure returns a randomly generated base domain prefix along with the computed base domain.
			Computed: true,
			ForceNew: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"base_domain_prefix": {
						Description: "The base domain prefix for the cluster ingress. Must be between 1 and 15 characters, begin with a lowercase letter, end with a lowercase letter or number, and contain only lowercase letters, numbers and hyphens. It will be used to configure ingress in the cluster through the subdomain \"BaseDomainPrefix.BaseDomain\".",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						// NOTE: O+C - If this field is omitted, Azure returns a randomly generated value.
						Computed: true,
						ValidateFunc: validation.All(
							validation.StringLenBetween(1, 15),
							validation.StringMatch(
								regexp.MustCompile(`^[a-z]([-a-z0-9]*[a-z0-9])?$`),
								"must begin with a lowercase letter, end with a lowercase letter or number, and contain only lowercase letters, numbers and hyphens",
							),
						),
					},
					"base_domain": {
						Description: "The base domain of the cluster.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"image_digest_mirror": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 240,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"mirrors": {
						Description: "A list of locations that may also contain the same images. Images can be pulled from these mirrors only if they are referenced by their digests. The mirrored location is obtained by replacing the part of the input reference that matches `source` by the mirrors entry. The order of mirrors in this list is treated as the user's desired priority, while `source` is by default considered lower priority than all mirrors. If all image pulls from the mirror list fail, the image will continue to be pulled from the repository in the pull spec. Other cluster configuration may impact the exact order mirrors are contacted in, or some mirrors may be contacted in parallel, so this should be considered a preference rather than a guarantee of ordering. Each entry uses one of the following formats: `host[:port]`, `host[:port]/namespace[/namespace...]` or `host[:port]/namespace[/namespace...]/repo`.",
						Type:        pluginsdk.TypeList,
						Required:    true,
						MinItems:    1,
						MaxItems:    255,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validation.StringLenBetween(1, 255),
						},
					},
					"source": {
						Description:  "The repository that users refer to, e.g. in image pull specifications. Setting `source` to a registry hostname, e.g. `docker.io`, `quay.io`, or `registry.redhat.io`, will match the image pull specification of the corresponding registry. Uses one of the following formats: `host[:port]`, `host[:port]/namespace[/namespace...]`, `host[:port]/namespace[/namespace...]/repo` or `[*.]host`.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringLenBetween(1, 255),
					},
				},
			},
		},

		"network": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			// NOTE: O+C - If this block is omitted, Azure returns the default values for each of the nested fields.
			Computed: true,
			ForceNew: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"host_prefix": {
						Description:  "The network host prefix.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      23,
						ValidateFunc: validation.IntBetween(0, 32),
						AtLeastOneOf: []string{"network.0.network_type", "network.0.pod_cidr", "network.0.service_cidr", "network.0.machine_cidr", "network.0.host_prefix"},
					},
					"machine_cidr": {
						Description:  "The IPv4 CIDR block from which to assign machine IP addresses.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      "10.0.0.0/16",
						ValidateFunc: validation.IsCIDRIPv4,
						AtLeastOneOf: []string{"network.0.network_type", "network.0.pod_cidr", "network.0.service_cidr", "network.0.machine_cidr", "network.0.host_prefix"},
					},
					"network_type": {
						Description:  "The main controller responsible for rendering the core networking components. ",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      hcpopenshiftclusters.NetworkTypeOVNKubernetes,
						ValidateFunc: validation.StringInSlice(hcpopenshiftclusters.PossibleValuesForNetworkType(), false),
						AtLeastOneOf: []string{"network.0.network_type", "network.0.pod_cidr", "network.0.service_cidr", "network.0.machine_cidr", "network.0.host_prefix"},
					},
					"pod_cidr": {
						Description:  "The IPv4 CIDR for Pod IP addresses.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      "10.128.0.0/14",
						ValidateFunc: validation.IsCIDRIPv4,
						AtLeastOneOf: []string{"network.0.network_type", "network.0.pod_cidr", "network.0.service_cidr", "network.0.machine_cidr", "network.0.host_prefix"},
					},
					"service_cidr": {
						Description:  "The IPv4 CIDR block for assigned service IPs.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      "172.30.0.0/16",
						ValidateFunc: validation.IsCIDRIPv4,
						AtLeastOneOf: []string{"network.0.network_type", "network.0.pod_cidr", "network.0.service_cidr", "network.0.machine_cidr", "network.0.host_prefix"},
					},
				},
			},
		},

		"node_drain_timeout_in_minutes": {
			Description:  "The grace period for how long Pod Disruption Budget-protected workloads will be respected during any node draining operation. After this grace period, any workloads protected by Pod Disruption Budgets that have not been successfully drained from a node will be forcibly evicted. This is especially relevant to cluster upgrades. Valid values are in minutes and from `0` to `10080` minutes (1 week). `0` means that the NodePool can be drained without any time limitation. This value is used as a default for all NodePools. It can be overridden by specifying `node_drain_timeout_in_minutes` for a given NodePool.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			Default:      0,
			ValidateFunc: validation.IntBetween(0, 10080),
		},

		"tags": commonschema.Tags(),
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"console_url": {
			Description: "The cluster web console URL endpoint.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}
