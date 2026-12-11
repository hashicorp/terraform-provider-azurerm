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
			Type:     pluginsdk.TypeString,
			Required: true,
			ForceNew: true,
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
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      900,
						ValidateFunc: validation.IntAtLeast(0),
					},
					"max_nodes_total": {
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      0,
						ValidateFunc: validation.IntAtLeast(0),
					},
					"max_pod_grace_period_seconds": {
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      600,
						ValidateFunc: validation.IntAtLeast(0),
					},
					"pod_priority_threshold": {
						Type:     pluginsdk.TypeInt,
						Optional: true,
						Default:  -10,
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
																		Type:         pluginsdk.TypeString,
																		Required:     true,
																		ForceNew:     true,
																		ValidateFunc: validation.StringLenBetween(1, 255),
																	},
																	"version": {
																		Type:         pluginsdk.TypeString,
																		Required:     true,
																		ValidateFunc: validation.StringLenBetween(1, 255),
																	},
																},
															},
														},
														"vault_name": {
															Type:         pluginsdk.TypeString,
															Required:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringLenBetween(1, 255),
														},
														"visibility": {
															Type:         pluginsdk.TypeString,
															Required:     true,
															ForceNew:     true,
															ValidateFunc: validation.StringInSlice(hcpopenshiftclusters.PossibleValuesForKeyVaultVisibility(), false),
														},
														"key_vault_type": {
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
												Type:     pluginsdk.TypeMap,
												Required: true,
												Elem: &pluginsdk.Schema{
													Type:         pluginsdk.TypeString,
													ValidateFunc: commonids.ValidateUserAssignedIdentityID,
												},
											},
											"data_plane_operators": {
												Type:     pluginsdk.TypeMap,
												Required: true,
												Elem: &pluginsdk.Schema{
													Type:         pluginsdk.TypeString,
													ValidateFunc: commonids.ValidateUserAssignedIdentityID,
												},
											},
											"service_user_assigned_identity_id": {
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
						Type:         pluginsdk.TypeString,
						Required:     true,
						ForceNew:     true,
						ValidateFunc: commonids.ValidateSubnetID,
					},
					"vnet_integration_subnet_id": {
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
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: commonids.ValidateUserAssignedIdentityID,
								},
							},
						},
					},
					"managed_resource_group_name": {
						Type:     pluginsdk.TypeString,
						Optional: true,
						// NOTE: O+C - If this field is omitted, Azure returns a randomly generated value.
						Computed:     true,
						ForceNew:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"outbound_type": {
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ForceNew:     true,
						Default:      string(hcpopenshiftclusters.OutboundTypeLoadBalancer),
						ValidateFunc: validation.StringInSlice(hcpopenshiftclusters.PossibleValuesForOutboundType(), false),
					},
					"issuer_url": {
						Type:     pluginsdk.TypeString,
						Computed: true,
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
						Type:     pluginsdk.TypeString,
						Required: true,
						ValidateFunc: validation.StringMatch(
							regexp.MustCompile(`^\d+\.\d+$`),
							"must be in the format `X.Y` (for example, `4.20`)",
						),
					},
					"channel_group": {
						Type:     pluginsdk.TypeString,
						Optional: true,
						Default:  "stable",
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
						Type:     pluginsdk.TypeSet,
						Optional: true,
						MinItems: 1,
						MaxItems: 500,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validation.IsCIDRIPv4,
						},
					},
					"visibility": {
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ForceNew:     true,
						Default:      hcpopenshiftclusters.VisibilityPublic,
						ValidateFunc: validation.StringInSlice(hcpopenshiftclusters.PossibleValuesForVisibility(), false),
					},
					"url": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
				},
			},
		},

		"crypto_restrictions": {
			Type:     pluginsdk.TypeString,
			Optional: true,
			ForceNew: true,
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
						Type:     pluginsdk.TypeString,
						Optional: true,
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
						Type:     pluginsdk.TypeString,
						Computed: true,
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
						Type:     pluginsdk.TypeList,
						Required: true,
						MinItems: 1,
						MaxItems: 255,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validation.StringLenBetween(1, 255),
						},
					},
					"source": {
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
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      23,
						ValidateFunc: validation.IntBetween(0, 32),
						AtLeastOneOf: []string{"network.0.network_type", "network.0.pod_cidr", "network.0.service_cidr", "network.0.machine_cidr", "network.0.host_prefix"},
					},
					"machine_cidr": {
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      "10.0.0.0/16",
						ValidateFunc: validation.IsCIDRIPv4,
						AtLeastOneOf: []string{"network.0.network_type", "network.0.pod_cidr", "network.0.service_cidr", "network.0.machine_cidr", "network.0.host_prefix"},
					},
					"network_type": {
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      hcpopenshiftclusters.NetworkTypeOVNKubernetes,
						ValidateFunc: validation.StringInSlice(hcpopenshiftclusters.PossibleValuesForNetworkType(), false),
						AtLeastOneOf: []string{"network.0.network_type", "network.0.pod_cidr", "network.0.service_cidr", "network.0.machine_cidr", "network.0.host_prefix"},
					},
					"pod_cidr": {
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      "10.128.0.0/14",
						ValidateFunc: validation.IsCIDRIPv4,
						AtLeastOneOf: []string{"network.0.network_type", "network.0.pod_cidr", "network.0.service_cidr", "network.0.machine_cidr", "network.0.host_prefix"},
					},
					"service_cidr": {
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
			Type:     pluginsdk.TypeString,
			Computed: true,
		},
	}
}
