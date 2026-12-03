// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/zones"
	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2022-03-01/capacityreservationgroups"
	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2022-03-01/proximityplacementgroups"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-07-01/agentpools"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-07-01/managedclusters"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-07-01/snapshots"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/applicationsecuritygroups"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/publicipprefixes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func SchemaDefaultNodePool() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Description: "The configuration for `System` mode node pool.",
		Type:        pluginsdk.TypeList,
		Required:    true,
		MaxItems:    1,
		Elem: &pluginsdk.Resource{
			Schema: func() map[string]*pluginsdk.Schema {
				return map[string]*pluginsdk.Schema{
					// Required and conditionally ForceNew: updating `name` back to name when it's been set to the value
					// of `temporary_name_for_rotation` during the resizing of the default node pool should be allowed and
					// not force cluster recreation
					"name": {
						Description:  "The name which should be used for the default Kubernetes Node Pool.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validate.KubernetesAgentPoolName,
					},

					"temporary_name_for_rotation": {
						Description:  "The name of the temporary node pool used to cycle the default node pool for VM resizing.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validate.KubernetesAgentPoolName,
					},

					"type": {
						Description: "The type of Node Pool which should be created.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						ForceNew:    true,
						Default:     string(managedclusters.AgentPoolTypeVirtualMachineScaleSets),
						ValidateFunc: validation.StringInSlice([]string{
							string(managedclusters.AgentPoolTypeVirtualMachineScaleSets),
						}, false),
					},

					"vm_size": {
						Description: "The size of the Virtual Machine, such as `Standard_DS2_v2`. `temporary_name_for_rotation` must be specified when attempting a resize.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						// NOTE: O+C AKS RP provides a new feature that will automatically select an available vm size when it's omitted.
						Computed:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"capacity_reservation_group_id": {
						Description:  "The ID of the Capacity Reservation Group within which this AKS Cluster should be created.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ForceNew:     true,
						ValidateFunc: capacityreservationgroups.ValidateCapacityReservationGroupID,
					},

					"kubelet_config": SchemaNodePoolKubeletConfig(),

					"linux_os_config": SchemaNodePoolLinuxOSConfig(),

					"local_dns": SchemaNodePoolLocalDNSProfile(),

					"fips_enabled": {
						Description: "Whether the nodes in this Node Pool should have Federal Information Processing Standard enabled. `temporary_name_for_rotation` must be specified when changing this block.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
					},

					"gpu_instance": {
						Description:  "The GPU MIG instance profile for supported GPU VM SKU.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ForceNew:     true,
						ValidateFunc: validation.StringInSlice(managedclusters.PossibleValuesForGPUInstanceProfile(), false),
					},

					"gpu_driver": {
						Description:  "The driver type for GPU nodes.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ForceNew:     true,
						ValidateFunc: validation.StringInSlice(agentpools.PossibleValuesForGPUDriver(), false),
					},

					"kubelet_disk_type": {
						Description:  "The type of disk used by kubelet. `temporary_name_for_rotation` must be specified when changing this block.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Computed:     true, // azignore:AZS007 - pre-existing violation
						ValidateFunc: validation.StringInSlice(managedclusters.PossibleValuesForKubeletDiskType(), false),
					},

					"max_count": {
						Description: "The maximum number of nodes which should exist in this Node Pool. If specified this must be between `1` and `1000`.",
						Type:        pluginsdk.TypeInt,
						Optional:    true,
						// NOTE: rather than setting `0` users should instead pass `null` here
						ValidateFunc: validation.IntBetween(1, 1000),
					},

					"max_pods": {
						Description: "The maximum number of pods that can run on each agent. `temporary_name_for_rotation` must be specified when changing this property.",
						Type:        pluginsdk.TypeInt,
						Optional:    true,
						Computed:    true, // azignore:AZS007 - pre-existing violation
					},

					"min_count": {
						Description: "The minimum number of nodes which should exist in this Node Pool. If specified this must be between `1` and `1000`.",
						Type:        pluginsdk.TypeInt,
						Optional:    true,
						// NOTE: rather than setting `0` users should instead pass `null` here
						ValidateFunc: validation.IntBetween(1, 1000),
					},

					"node_network_profile": SchemaNodePoolNetworkProfile(),

					"node_count": {
						Description:  "The initial number of nodes which should exist in this Node Pool. If specified this must be between `1` and `1000` and between `min_count` and `max_count`.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Computed:     true, // azignore:AZS007 - pre-existing violation
						ValidateFunc: validation.IntBetween(1, 1000),
					},

					"node_labels": {
						Description: "A map of Kubernetes labels which should be applied to nodes in the Default Node Pool.",
						Type:        pluginsdk.TypeMap,
						Optional:    true,
						Computed:    true, // azignore:AZS007 - pre-existing violation
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},

					"node_public_ip_prefix_id": {
						Description:  "Resource ID for the Public IP Addresses Prefix for the nodes in this Node Pool. `node_public_ip_enabled` should be `true`.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ForceNew:     true,
						ValidateFunc: publicipprefixes.ValidatePublicIPPrefixID,
						RequiredWith: []string{"default_node_pool.0.node_public_ip_enabled"},
					},

					"tags": commonschema.Tags(),

					"os_disk_size_gb": {
						Description:  "The size of the OS Disk which should be used for each agent in the Node Pool. `temporary_name_for_rotation` must be specified when attempting a change.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Computed:     true, // azignore:AZS007 - pre-existing violation
						ValidateFunc: validation.IntAtLeast(1),
					},

					"os_disk_type": {
						Description:  "The type of disk which should be used for the Operating System. `temporary_name_for_rotation` must be specified when attempting a change.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      agentpools.OSDiskTypeManaged,
						ValidateFunc: validation.StringInSlice(managedclusters.PossibleValuesForOSDiskType(), false),
					},

					"os_sku": {
						Description: "The OS SKU used by the agent pool. If not specified, changing between `AzureLinux` and `Ubuntu` does not replace the resource; otherwise `temporary_name_for_rotation` must be specified when attempting a change.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						// Note: O+C because defaults to Ubuntu if using Linux
						Computed: true,
						ValidateFunc: validation.StringInSlice([]string{
							string(agentpools.OSSKUAzureLinux),
							string(agentpools.OSSKUAzureLinuxThree),
							string(agentpools.OSSKUUbuntu),
							string(agentpools.OSSKUUbuntuTwoTwoZeroFour),
							string(agentpools.OSSKUUbuntuTwoFourZeroFour),
							string(agentpools.OSSKUWindowsTwoZeroOneNine),
							string(agentpools.OSSKUWindowsTwoZeroTwoTwo),
							string(agentpools.OSSKUWindowsTwoZeroTwoFive),
						}, false),
					},

					"ultra_ssd_enabled": {
						Description: "Used to specify whether the UltraSSD is enabled in the Default Node Pool. See [the documentation](https://learn.microsoft.com/azure/aks/use-ultra-disks) for more information. `temporary_name_for_rotation` must be specified when attempting a change.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},

					"vnet_subnet_id": {
						Description:  "The ID of a Subnet where the Kubernetes Node Pool should exist.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: commonids.ValidateSubnetID,
					},
					"orchestrator_version": {
						Description:      "Version of Kubernetes used for the Agents. If not specified, the default node pool will be created with the version specified by `kubernetes_version`. If both are unspecified, the latest recommended version will be used at provisioning time (but won't auto-upgrade). AKS does not require an exact patch version to be specified, minor version aliases such as `1.22` are also supported. - The minor version's latest GA patch is automatically chosen in that case. More details can be found in [the documentation](https://learn.microsoft.com/azure/aks/supported-kubernetes-versions?tabs=azure-cli#alias-minor-version).",
						Type:             pluginsdk.TypeString,
						Optional:         true,
						Computed:         true, // azignore:AZS007 - pre-existing violation
						ValidateFunc:     validation.StringIsNotEmpty,
						DiffSuppressFunc: SuppressKubernetesVersionDiff,
					},
					"pod_subnet_id": {
						Description:  "The ID of the Subnet where the pods in the default Node Pool should exist.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: commonids.ValidateSubnetID,
					},
					"proximity_placement_group_id": {
						Description:  "The ID of the Proximity Placement Group.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ForceNew:     true,
						ValidateFunc: proximityplacementgroups.ValidateProximityPlacementGroupID,
					},
					"only_critical_addons_enabled": {
						Description: "Enabling this option will taint default node pool with `CriticalAddonsOnly=true:NoSchedule` taint. `temporary_name_for_rotation` must be specified when changing this property.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
					},

					"scale_down_mode": {
						Description:  "The autoscaling behaviour of the Kubernetes Cluster.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      string(managedclusters.ScaleDownModeDelete),
						ValidateFunc: validation.StringInSlice(managedclusters.PossibleValuesForScaleDownMode(), false),
					},

					"security": SchemaNodePoolSecurity("default_node_pool.0.security"),

					"snapshot_id": {
						Description:  "The ID of the Snapshot which should be used to create this default Node Pool. `temporary_name_for_rotation` must be specified when changing this property.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: snapshots.ValidateSnapshotID,
					},

					"host_group_id": {
						Description:  "The ID of the Host Group within which this AKS Cluster should be created.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ForceNew:     true,
						ValidateFunc: validation.AsGeneratedID(commonids.ParseDedicatedHostGroupIDInsensitively),
					},

					"upgrade_settings": UpgradeSettingsSchemaClusterDefaultNodePool(),

					"workload_runtime": {
						Description: "The workload runtime used by the node pool.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						Computed:    true, // azignore:AZS007 - pre-existing violation
						ValidateFunc: validation.StringInSlice([]string{
							string(managedclusters.WorkloadRuntimeKataVMIsolation),
							string(managedclusters.WorkloadRuntimeOCIContainer),
						}, false),
					},

					"zones": commonschema.ZonesMultipleOptional(),

					"auto_scaling_enabled": {
						Description: "Whether [the Kubernetes Auto Scaler](https://learn.microsoft.com/azure/aks/cluster-autoscaler) should be enabled for this Node Pool.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
					},

					"node_public_ip_enabled": {
						Description: "Whether nodes in this Node Pool should have a Public IP Address. `temporary_name_for_rotation` must be specified when changing this property.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
					},

					"host_encryption_enabled": {
						Description: "Whether the nodes in the Default Node Pool should have host encryption enabled. `temporary_name_for_rotation` must be specified when changing this property.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
					},
				}
			}(),
		},
	}
}

func SchemaNodePoolSecurity(path string) *pluginsdk.Schema {
	secureBootPath := path + ".0.secure_boot_enabled"
	vtpmPath := path + ".0.vtpm_enabled"

	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 1,
		DiffSuppressFunc: func(k, old, new string, d *pluginsdk.ResourceData) bool {
			if k != path+".#" {
				return false
			}

			if old == "1" && new == "0" {
				oldSecureBoot, _ := d.GetChange(secureBootPath)
				oldVtpmPath, _ := d.GetChange(vtpmPath)
				if !oldSecureBoot.(bool) && !oldVtpmPath.(bool) {
					return true
				}
			}

			return false
		},

		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"secure_boot_enabled": {
					Description:  "Whether to enable Secure Boot for this Node Pool.",
					Type:         pluginsdk.TypeBool,
					Optional:     true,
					Default:      false,
					AtLeastOneOf: []string{secureBootPath, vtpmPath},
				},

				"vtpm_enabled": {
					Description:  "Whether to enable vTPM for this Node Pool.",
					Type:         pluginsdk.TypeBool,
					Optional:     true,
					Default:      false,
					AtLeastOneOf: []string{secureBootPath, vtpmPath},
				},
			},
		},
	}
}

func SchemaNodePoolKubeletConfig() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Description: "`temporary_name_for_rotation` must be specified when changing this block.",
		Type:        pluginsdk.TypeList,
		Optional:    true,
		MaxItems:    1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"cpu_manager_policy": {
					Description: "The CPU Manager policy to use.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					ValidateFunc: validation.StringInSlice([]string{
						"none",
						"static",
					}, false),
				},

				"cpu_cfs_quota_enabled": {
					Description: "Whether CPU CFS quota enforcement for containers is enabled.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     true,
				},

				"cpu_cfs_quota_period": {
					Description: "The CPU CFS quota period value.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
				},

				"image_gc_high_threshold": {
					Description:  "The percent of disk usage above which image garbage collection is always run.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(0, 100),
				},

				"image_gc_low_threshold": {
					Description:  "The percent of disk usage lower than which image garbage collection is never run.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(0, 100),
				},

				"topology_manager_policy": {
					Description: "The Topology Manager policy to use.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					ValidateFunc: validation.StringInSlice([]string{
						"none",
						"best-effort",
						"restricted",
						"single-numa-node",
					}, false),
				},

				"allowed_unsafe_sysctls": {
					Description: "The allow list of unsafe sysctls command or patterns (ending in `*`).",
					Type:        pluginsdk.TypeSet,
					Optional:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"container_log_max_size_mb": {
					Description: "The maximum size (e.g. 10MB) of container log file before it is rotated.",
					Type:        pluginsdk.TypeInt,
					Optional:    true,
				},

				"container_log_max_files": {
					Description:  "The maximum number of container log files that can be present for a container.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntAtLeast(2),
				},

				"pod_max_pid": {
					Description: "The maximum number of processes per pod.",
					Type:        pluginsdk.TypeInt,
					Optional:    true,
				},
			},
		},
	}
}

func SchemaNodePoolLinuxOSConfig() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Description: "`temporary_name_for_rotation` must be specified when changing this block.",
		Type:        pluginsdk.TypeList,
		Optional:    true,
		MaxItems:    1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"sysctl_config": SchemaNodePoolSysctlConfig(),

				"transparent_huge_page": {
					Description: "The Transparent Huge Page configuration.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					ValidateFunc: validation.StringInSlice([]string{
						"always",
						"madvise",
						"never",
					}, false),
				},

				"transparent_huge_page_defrag": {
					Description: "The defrag configuration for Transparent Huge Page.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					ValidateFunc: validation.StringInSlice([]string{
						"always",
						"defer",
						"defer+madvise",
						"madvise",
						"never",
					}, false),
				},

				"swap_file_size_mb": {
					Description: "The size of the swap file on each node in MB.",
					Type:        pluginsdk.TypeInt,
					Optional:    true,
				},
			},
		},
	}
}

func SchemaNodePoolSysctlConfig() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"fs_aio_max_nr": {
					Description:  "The sysctl setting fs.aio-max-nr.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(65536, 6553500),
				},

				"fs_file_max": {
					Description:  "The sysctl setting fs.file-max.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(8192, 12000500),
				},

				"fs_inotify_max_user_watches": {
					Description:  "The sysctl setting fs.inotify.max_user_watches.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(781250, 2097152),
				},

				"fs_nr_open": {
					Description:  "The sysctl setting fs.nr_open.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(8192, 20000500),
				},

				"kernel_threads_max": {
					Description:  "The sysctl setting kernel.threads-max.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(20, 513785),
				},

				"net_core_netdev_max_backlog": {
					Description:  "The sysctl setting net.core.netdev_max_backlog.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(1000, 3240000),
				},

				"net_core_optmem_max": {
					Description:  "The sysctl setting net.core.optmem_max.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(20480, 4194304),
				},

				"net_core_rmem_default": {
					Description:  "The sysctl setting net.core.rmem_default.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(212992, 134217728),
				},

				"net_core_rmem_max": {
					Description:  "The sysctl setting net.core.rmem_max.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(212992, 134217728),
				},

				"net_core_somaxconn": {
					Description:  "The sysctl setting net.core.somaxconn.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(4096, 3240000),
				},

				"net_core_wmem_default": {
					Description:  "The sysctl setting net.core.wmem_default.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(212992, 134217728),
				},

				"net_core_wmem_max": {
					Description:  "The sysctl setting net.core.wmem_max.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(212992, 134217728),
				},

				"net_ipv4_ip_local_port_range_min": {
					Description:  "The sysctl setting net.ipv4.ip_local_port_range min value.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(1024, 60999),
				},

				"net_ipv4_ip_local_port_range_max": {
					Description:  "The sysctl setting net.ipv4.ip_local_port_range max value.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(32768, 65535),
				},

				"net_ipv4_neigh_default_gc_thresh1": {
					Description:  "The sysctl setting net.ipv4.neigh.default.gc_thresh1.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(128, 80000),
				},

				"net_ipv4_neigh_default_gc_thresh2": {
					Description:  "The sysctl setting net.ipv4.neigh.default.gc_thresh2.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(512, 90000),
				},

				"net_ipv4_neigh_default_gc_thresh3": {
					Description:  "The sysctl setting net.ipv4.neigh.default.gc_thresh3.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(1024, 100000),
				},

				"net_ipv4_tcp_fin_timeout": {
					Description:  "The sysctl setting net.ipv4.tcp_fin_timeout.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(5, 120),
				},

				"net_ipv4_tcp_keepalive_intvl": {
					Description:  "The sysctl setting net.ipv4.tcp_keepalive_intvl.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(10, 90),
				},

				"net_ipv4_tcp_keepalive_probes": {
					Description:  "The sysctl setting net.ipv4.tcp_keepalive_probes.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(1, 15),
				},

				"net_ipv4_tcp_keepalive_time": {
					Description:  "The sysctl setting net.ipv4.tcp_keepalive_time.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(30, 432000),
				},

				"net_ipv4_tcp_max_syn_backlog": {
					Description:  "The sysctl setting net.ipv4.tcp_max_syn_backlog.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(128, 3240000),
				},

				"net_ipv4_tcp_max_tw_buckets": {
					Description:  "The sysctl setting net.ipv4.tcp_max_tw_buckets.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(8000, 1440000),
				},

				"net_ipv4_tcp_tw_reuse": {
					Description: "Whether sysctl setting net.ipv4.tcp_tw_reuse is enabled.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
				},

				"net_netfilter_nf_conntrack_buckets": {
					Description:  "The sysctl setting net.netfilter.nf_conntrack_buckets.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(65536, 524288),
				},

				"net_netfilter_nf_conntrack_max": {
					Description:  "The sysctl setting net.netfilter.nf_conntrack_max.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(131072, 2097152),
				},

				"vm_max_map_count": {
					Description:  "The sysctl setting vm.max_map_count.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(65530, 262144),
				},

				"vm_swappiness": {
					Description:  "The sysctl setting vm.swappiness.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(0, 100),
				},

				"vm_vfs_cache_pressure": {
					Description:  "The sysctl setting vm.vfs_cache_pressure.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(0, 100),
				},
			},
		},
	}
}

func SchemaNodePoolLocalDNSProfile() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Description: "The Local DNS configuration for this Node Pool.",
		Type:        pluginsdk.TypeList,
		Optional:    true,
		MaxItems:    1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"kube_dns_override": {
					Description: "Override settings for `kube-dns`.",
					Type:        pluginsdk.TypeSet,
					Optional:    true,
					Set:         LocalDNSOverrideSetHash,
					Elem: &pluginsdk.Resource{
						Schema: schemaLocalDNSOverride(),
					},
				},

				"virtual_network_dns_override": {
					Description: "Override settings for Virtual Network DNS.",
					Type:        pluginsdk.TypeSet,
					Optional:    true,
					Set:         LocalDNSOverrideSetHash,
					Elem: &pluginsdk.Resource{
						Schema: schemaLocalDNSOverride(),
					},
				},

				"mode": {
					Description: "The mode of the Local DNS Profile.",
					Type:        pluginsdk.TypeString,
					Required:    true,
					ValidateFunc: validation.StringInSlice(slices.DeleteFunc(agentpools.PossibleValuesForLocalDNSMode(), func(s string) bool {
						return strings.EqualFold(s, string(agentpools.LocalDNSModeDisabled))
					}), false),
				},
			},
		},
	}
}

func LocalDNSOverrideSetHash(v any) int {
	m := v.(map[string]any)
	var buf bytes.Buffer

	if val, ok := m["domain"].(string); ok && val != "" {
		fmt.Fprintf(&buf, "%s-", val)
	}

	if val, ok := m["cache_duration_in_seconds"].(int); ok {
		fmt.Fprintf(&buf, "%d-", val)
	}

	if val, ok := m["forward_destination"].(string); ok && val != "" {
		fmt.Fprintf(&buf, "%s-", val)
	}

	if val, ok := m["forward_policy"].(string); ok && val != "" {
		fmt.Fprintf(&buf, "%s-", val)
	}

	if val, ok := m["maximum_concurrent"].(int); ok {
		fmt.Fprintf(&buf, "%d-", val)
	}

	if val, ok := m["protocol"].(string); ok && val != "" {
		fmt.Fprintf(&buf, "%s-", val)
	}

	if val, ok := m["query_logging"].(string); ok && val != "" {
		fmt.Fprintf(&buf, "%s-", val)
	}

	if val, ok := m["serve_stale"].(string); ok && val != "" {
		fmt.Fprintf(&buf, "%s-", val)
	}

	if val, ok := m["serve_stale_duration_in_seconds"].(int); ok {
		fmt.Fprintf(&buf, "%d-", val)
	}

	return pluginsdk.HashString(buf.String())
}

func schemaLocalDNSOverride() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"domain": {
			Description:  "The domain to override.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringIsNotWhiteSpace,
		},

		"cache_duration_in_seconds": {
			Description:  "The cache duration in seconds.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			Default:      3600,                             // Note: API sets 0 in the return body, i.e. no limit, however, the service actually internally has a default of 3600 until set, so we send the default.
			ValidateFunc: validation.IntBetween(0, 604800), // Technically this can be much larger, but the accepted max at DNS providers is 604,800 (7 days)
		},

		"forward_destination": {
			Description:  "The forward destination.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringInSlice(agentpools.PossibleValuesForLocalDNSForwardDestination(), false),
		},

		"forward_policy": {
			Description:  "The forward policy.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringInSlice(agentpools.PossibleValuesForLocalDNSForwardPolicy(), false),
		},

		"maximum_concurrent": {
			Description:  "The maximum number of concurrent queries.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			Default:      1000, // Note: API sets 0 in the return body if omitted, however, the service actually internally has a default of 1000 until set, so we send the default.
			ValidateFunc: validation.IntAtLeast(0),
		},

		"protocol": {
			Description:  "The protocol.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringInSlice(agentpools.PossibleValuesForLocalDNSProtocol(), false),
		},

		"query_logging": {
			Description:  "The query logging configuration.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringInSlice(agentpools.PossibleValuesForLocalDNSQueryLogging(), false),
		},

		"serve_stale": {
			Description:  "The serve stale configuration.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringInSlice(agentpools.PossibleValuesForLocalDNSServeStale(), false),
		},

		"serve_stale_duration_in_seconds": {
			Description:  "The serve stale duration in seconds.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			Default:      0,
			ValidateFunc: validation.IntAtLeast(0),
		},
	}
}

func SchemaNodePoolNetworkProfile() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"allowed_host_ports": {
					Type:     pluginsdk.TypeList,
					Optional: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"port_start": {
								Description:  "The start of the port range.",
								Type:         pluginsdk.TypeInt,
								Optional:     true,
								ValidateFunc: validation.IntBetween(1, 65535),
							},

							"port_end": {
								Description:  "The end of the port range.",
								Type:         pluginsdk.TypeInt,
								Optional:     true,
								ValidateFunc: validation.IntBetween(1, 65535),
							},

							"protocol": {
								Description:  "The protocol of the port range.",
								Type:         pluginsdk.TypeString,
								Optional:     true,
								ValidateFunc: validation.StringInSlice(agentpools.PossibleValuesForProtocol(), false),
							},
						},
					},
				},

				"application_security_group_ids": {
					Description: "A list of Application Security Group IDs which should be associated with this Node Pool.",
					Type:        pluginsdk.TypeList,
					Optional:    true,
					Elem: &pluginsdk.Schema{
						Type:         pluginsdk.TypeString,
						ValidateFunc: applicationsecuritygroups.ValidateApplicationSecurityGroupID,
					},
				},

				"node_public_ip_tags": {
					Description: "A mapping of tags to the instance-level public IPs.",
					Type:        pluginsdk.TypeMap,
					Optional:    true,
					ForceNew:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},
			},
		},
	}
}

func UpgradeSettingsSchemaClusterDefaultNodePool() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"max_surge": {
					Description: "The maximum number or percentage of nodes which will be added to the Node Pool size during an upgrade.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},
				"drain_timeout_in_minutes": {
					Description: "The amount of time in minutes to wait on eviction of pods and graceful termination per node. This eviction wait time honours pod disruption budgets for upgrades. If this time is exceeded, the upgrade fails. Unsetting this after configuring it will force a new resource to be created.",
					Type:        pluginsdk.TypeInt,
					Optional:    true,
				},
				"node_soak_duration_in_minutes": {
					Description:  "The amount of time in minutes to wait after draining a node and before reimaging and moving on to next node.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(0, 30),
				},
				"undrainable_node_behavior": {
					Description:  "The action when a node is undrainable during upgrade. Unsetting this after configuring it will force a new resource to be created.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringInSlice(agentpools.PossibleValuesForUndrainableNodeBehavior(), true),
				},
			},
		},
	}
}

func convertLocalDNSOverrideToAgentPool(v managedclusters.LocalDNSOverride) agentpools.LocalDNSOverride {
	var override agentpools.LocalDNSOverride
	override.CacheDurationInSeconds = v.CacheDurationInSeconds
	if v.ForwardDestination != nil {
		override.ForwardDestination = pointer.ToEnum[agentpools.LocalDNSForwardDestination](string(*v.ForwardDestination))
	}
	if v.ForwardPolicy != nil {
		override.ForwardPolicy = pointer.ToEnum[agentpools.LocalDNSForwardPolicy](string(*v.ForwardPolicy))
	}
	override.MaxConcurrent = v.MaxConcurrent
	if v.Protocol != nil {
		override.Protocol = pointer.ToEnum[agentpools.LocalDNSProtocol](string(*v.Protocol))
	}
	if v.QueryLogging != nil {
		override.QueryLogging = pointer.ToEnum[agentpools.LocalDNSQueryLogging](string(*v.QueryLogging))
	}
	if v.ServeStale != nil {
		override.ServeStale = pointer.ToEnum[agentpools.LocalDNSServeStale](string(*v.ServeStale))
	}
	override.ServeStaleDurationInSeconds = v.ServeStaleDurationInSeconds
	return override
}

func ConvertDefaultNodePoolToAgentPool(input *[]managedclusters.ManagedClusterAgentPoolProfile) agentpools.AgentPool {
	defaultCluster := (*input)[0]

	agentpool := agentpools.AgentPool{
		Name: &defaultCluster.Name,
		Properties: &agentpools.ManagedClusterAgentPoolProfileProperties{
			CapacityReservationGroupID: defaultCluster.CapacityReservationGroupID,
			Count:                      defaultCluster.Count,
			VMSize:                     defaultCluster.VMSize,
			OsDiskSizeGB:               defaultCluster.OsDiskSizeGB,
			VnetSubnetID:               defaultCluster.VnetSubnetID,
			MaxPods:                    defaultCluster.MaxPods,
			MaxCount:                   defaultCluster.MaxCount,
			MinCount:                   defaultCluster.MinCount,
			EnableAutoScaling:          defaultCluster.EnableAutoScaling,
			EnableEncryptionAtHost:     defaultCluster.EnableEncryptionAtHost,
			EnableFIPS:                 defaultCluster.EnableFIPS,
			EnableUltraSSD:             defaultCluster.EnableUltraSSD,
			OrchestratorVersion:        defaultCluster.OrchestratorVersion,
			ProximityPlacementGroupID:  defaultCluster.ProximityPlacementGroupID,
			AvailabilityZones:          defaultCluster.AvailabilityZones,
			EnableNodePublicIP:         defaultCluster.EnableNodePublicIP,
			NodePublicIPPrefixID:       defaultCluster.NodePublicIPPrefixID,
			SpotMaxPrice:               defaultCluster.SpotMaxPrice,
			NodeLabels:                 defaultCluster.NodeLabels,
			NodeTaints:                 defaultCluster.NodeTaints,
			PodSubnetID:                defaultCluster.PodSubnetID,
			Tags:                       defaultCluster.Tags,
		},
	}

	if osDisktypeNodePool := defaultCluster.OsDiskType; osDisktypeNodePool != nil {
		agentpool.Properties.OsDiskType = pointer.ToEnum[agentpools.OSDiskType](string(*osDisktypeNodePool))
	}
	if kubeletConfigNodePool := defaultCluster.KubeletConfig; kubeletConfigNodePool != nil {
		kubeletConfig := agentpools.KubeletConfig{
			AllowedUnsafeSysctls:  kubeletConfigNodePool.AllowedUnsafeSysctls,
			ContainerLogMaxFiles:  kubeletConfigNodePool.ContainerLogMaxFiles,
			ContainerLogMaxSizeMB: kubeletConfigNodePool.ContainerLogMaxSizeMB,
			CpuCfsQuota:           kubeletConfigNodePool.CpuCfsQuota,
			CpuCfsQuotaPeriod:     kubeletConfigNodePool.CpuCfsQuotaPeriod,
			CpuManagerPolicy:      kubeletConfigNodePool.CpuManagerPolicy,
			FailSwapOn:            kubeletConfigNodePool.FailSwapOn,
			ImageGcHighThreshold:  kubeletConfigNodePool.ImageGcHighThreshold,
			ImageGcLowThreshold:   kubeletConfigNodePool.ImageGcLowThreshold,
			PodMaxPids:            kubeletConfigNodePool.PodMaxPids,
			TopologyManagerPolicy: kubeletConfigNodePool.TopologyManagerPolicy,
		}
		agentpool.Properties.KubeletConfig = &kubeletConfig
	}
	if linuxOsConfigRaw := defaultCluster.LinuxOSConfig; linuxOsConfigRaw != nil {
		linuxOsConfig := agentpools.LinuxOSConfig{
			SwapFileSizeMB:             linuxOsConfigRaw.SwapFileSizeMB,
			TransparentHugePageDefrag:  linuxOsConfigRaw.TransparentHugePageDefrag,
			TransparentHugePageEnabled: linuxOsConfigRaw.TransparentHugePageEnabled,
		}
		if sysctlsRaw := linuxOsConfigRaw.Sysctls; sysctlsRaw != nil {
			linuxOsConfig.Sysctls = pointer.To(agentpools.SysctlConfig(*sysctlsRaw))
		}
		agentpool.Properties.LinuxOSConfig = &linuxOsConfig
	}
	if networkProfileRaw := defaultCluster.NetworkProfile; networkProfileRaw != nil {
		networkProfile := agentpools.AgentPoolNetworkProfile{}
		if allowedHostPortsRaw := networkProfileRaw.AllowedHostPorts; allowedHostPortsRaw != nil {
			allowedHostPorts := make([]agentpools.PortRange, 0)
			for _, allowedHostPortRaw := range *allowedHostPortsRaw {
				allowedHostPorts = append(allowedHostPorts, agentpools.PortRange{
					PortStart: allowedHostPortRaw.PortStart,
					PortEnd:   allowedHostPortRaw.PortEnd,
					Protocol:  pointer.ToEnum[agentpools.Protocol](pointer.FromEnum(allowedHostPortRaw.Protocol)),
				})
			}
			networkProfile.AllowedHostPorts = &allowedHostPorts
		}
		networkProfile.ApplicationSecurityGroups = networkProfileRaw.ApplicationSecurityGroups
		if nodePublicIPTagsRaw := networkProfileRaw.NodePublicIPTags; nodePublicIPTagsRaw != nil {
			ipTags := make([]agentpools.IPTag, 0)
			for _, ipTagRaw := range *nodePublicIPTagsRaw {
				ipTags = append(ipTags, agentpools.IPTag{
					IPTagType: ipTagRaw.IPTagType,
					Tag:       ipTagRaw.Tag,
				})
			}
			networkProfile.NodePublicIPTags = &ipTags
		}
		agentpool.Properties.NetworkProfile = &networkProfile
	}
	if securityProfileRaw := defaultCluster.SecurityProfile; securityProfileRaw != nil {
		agentpool.Properties.SecurityProfile = &agentpools.AgentPoolSecurityProfile{
			EnableSecureBoot: securityProfileRaw.EnableSecureBoot,
			EnableVTPM:       securityProfileRaw.EnableVTPM,
		}

		// Because SSHAccess is related to security, ensure the value set outside of Terraform is preserved until it is exposed in the provider.
		if securityProfileRaw.SshAccess != nil {
			agentpool.Properties.SecurityProfile.SshAccess = pointer.ToEnum[agentpools.AgentPoolSSHAccess](string(*securityProfileRaw.SshAccess))
		}
	}
	if osTypeNodePool := defaultCluster.OsType; osTypeNodePool != nil {
		agentpool.Properties.OsType = pointer.ToEnum[agentpools.OSType](string(*osTypeNodePool))
	}
	if osSku := defaultCluster.OsSKU; osSku != nil {
		agentpool.Properties.OsSKU = pointer.ToEnum[agentpools.OSSKU](string(*osSku))
	}
	if kubeletDiskTypeNodePool := defaultCluster.KubeletDiskType; kubeletDiskTypeNodePool != nil {
		agentpool.Properties.KubeletDiskType = pointer.ToEnum[agentpools.KubeletDiskType](string(*kubeletDiskTypeNodePool))
	}
	if agentPoolTypeNodePool := defaultCluster.Type; agentPoolTypeNodePool != nil {
		agentpool.Properties.Type = pointer.ToEnum[agentpools.AgentPoolType](string(*agentPoolTypeNodePool))
	}
	if scaleSetPriorityNodePool := defaultCluster.ScaleSetPriority; scaleSetPriorityNodePool != nil {
		agentpool.Properties.ScaleSetPriority = pointer.ToEnum[agentpools.ScaleSetPriority](string(*scaleSetPriorityNodePool))
	}
	if scaleSetEvictionPolicyNodePool := defaultCluster.ScaleSetEvictionPolicy; scaleSetEvictionPolicyNodePool != nil {
		agentpool.Properties.ScaleSetEvictionPolicy = pointer.ToEnum[agentpools.ScaleSetEvictionPolicy](string(*scaleSetEvictionPolicyNodePool))
	}
	if modeNodePool := defaultCluster.Mode; modeNodePool != nil {
		agentpool.Properties.Mode = pointer.ToEnum[agentpools.AgentPoolMode](string(*modeNodePool))
	}
	if scaleDownModeNodePool := defaultCluster.ScaleDownMode; scaleDownModeNodePool != nil {
		agentpool.Properties.ScaleDownMode = pointer.ToEnum[agentpools.ScaleDownMode](string(*scaleDownModeNodePool))
	}
	agentpool.Properties.UpgradeSettings = &agentpools.AgentPoolUpgradeSettings{}
	if upgradeSettingsNodePool := defaultCluster.UpgradeSettings; upgradeSettingsNodePool != nil {
		if upgradeSettingsNodePool.MaxSurge != nil && *upgradeSettingsNodePool.MaxSurge != "" {
			agentpool.Properties.UpgradeSettings.MaxSurge = upgradeSettingsNodePool.MaxSurge
		}
		if upgradeSettingsNodePool.DrainTimeoutInMinutes != nil {
			agentpool.Properties.UpgradeSettings.DrainTimeoutInMinutes = upgradeSettingsNodePool.DrainTimeoutInMinutes
		}
		if upgradeSettingsNodePool.NodeSoakDurationInMinutes != nil {
			agentpool.Properties.UpgradeSettings.NodeSoakDurationInMinutes = upgradeSettingsNodePool.NodeSoakDurationInMinutes
		}
		if upgradeSettingsNodePool.UndrainableNodeBehavior != nil {
			agentpool.Properties.UpgradeSettings.UndrainableNodeBehavior = pointer.ToEnum[agentpools.UndrainableNodeBehavior](string(*upgradeSettingsNodePool.UndrainableNodeBehavior))
		}
	}
	if workloadRuntimeNodePool := defaultCluster.WorkloadRuntime; workloadRuntimeNodePool != nil {
		agentpool.Properties.WorkloadRuntime = pointer.ToEnum[agentpools.WorkloadRuntime](string(*workloadRuntimeNodePool))
	}

	if creationData := defaultCluster.CreationData; creationData != nil {
		if creationData.SourceResourceId != nil {
			agentpool.Properties.CreationData = &agentpools.CreationData{
				SourceResourceId: creationData.SourceResourceId,
			}
		}
	}

	if localDnsProfile := defaultCluster.LocalDNSProfile; localDnsProfile != nil {
		agentPoolProfile := &agentpools.LocalDNSProfile{}
		if localDnsProfile.Mode != nil {
			agentPoolProfile.Mode = pointer.ToEnum[agentpools.LocalDNSMode](string(*localDnsProfile.Mode))
		}
		if localDnsProfile.KubeDNSOverrides != nil {
			overrides := make(map[string]agentpools.LocalDNSOverride, len(*localDnsProfile.KubeDNSOverrides))
			for k, v := range *localDnsProfile.KubeDNSOverrides {
				overrides[k] = convertLocalDNSOverrideToAgentPool(v)
			}
			agentPoolProfile.KubeDNSOverrides = &overrides
		}
		if localDnsProfile.VnetDNSOverrides != nil {
			overrides := make(map[string]agentpools.LocalDNSOverride, len(*localDnsProfile.VnetDNSOverrides))
			for k, v := range *localDnsProfile.VnetDNSOverrides {
				overrides[k] = convertLocalDNSOverrideToAgentPool(v)
			}
			agentPoolProfile.VnetDNSOverrides = &overrides
		}
		agentpool.Properties.LocalDNSProfile = agentPoolProfile
	}

	if defaultCluster.GpuInstanceProfile != nil {
		agentpool.Properties.GpuInstanceProfile = pointer.ToEnum[agentpools.GPUInstanceProfile](string(*defaultCluster.GpuInstanceProfile))
	}

	return agentpool
}

func ExpandDefaultNodePool(d *pluginsdk.ResourceData) (*[]managedclusters.ManagedClusterAgentPoolProfile, error) {
	input := d.Get("default_node_pool").([]any)

	raw := input[0].(map[string]any)

	enableAutoScaling := raw["auto_scaling_enabled"].(bool)

	nodeLabelsRaw := raw["node_labels"].(map[string]any)
	nodeLabels := ExpandNodeLabels(nodeLabelsRaw)
	var nodeTaints *[]string

	criticalAddonsEnabled := raw["only_critical_addons_enabled"].(bool)
	if criticalAddonsEnabled {
		nodeTaints = pointer.To([]string{"CriticalAddonsOnly=true:NoSchedule"})
	}

	t := raw["tags"].(map[string]any)

	profile := managedclusters.ManagedClusterAgentPoolProfile{
		EnableAutoScaling:      pointer.To(enableAutoScaling),
		EnableFIPS:             pointer.To(raw["fips_enabled"].(bool)),
		EnableNodePublicIP:     pointer.To(raw["node_public_ip_enabled"].(bool)),
		EnableEncryptionAtHost: pointer.To(raw["host_encryption_enabled"].(bool)),
		KubeletDiskType:        pointer.ToEnum[managedclusters.KubeletDiskType](raw["kubelet_disk_type"].(string)),
		Name:                   raw["name"].(string),
		NodeLabels:             nodeLabels,
		NodeTaints:             nodeTaints,
		Tags:                   tags.Expand(t),
		Type:                   pointer.ToEnum[managedclusters.AgentPoolType](raw["type"].(string)),
		VMSize:                 pointer.To(raw["vm_size"].(string)),

		// at this time the default node pool has to be Linux or the AKS cluster fails to provision with:
		// Pods not in Running status: coredns-7fc597cc45-v5z7x,coredns-autoscaler-7ccc76bfbd-djl7j,metrics-server-cbd95f966-5rl97,tunnelfront-7d9884977b-wpbvn
		// Windows agents can be configured via the separate node pool resource
		OsType: pointer.To(managedclusters.OSTypeLinux),

		// without this set the API returns:
		// Code="MustDefineAtLeastOneSystemPool" Message="Must define at least one system pool."
		// since this is the "default" node pool we can assume this is a system node pool
		Mode: pointer.To(managedclusters.AgentPoolModeSystem),

		UpgradeSettings: ExpandClusterNodePoolUpgradeSettings(raw["upgrade_settings"].([]any)),

		// // TODO: support these in time
		// ScaleSetEvictionPolicy: "",
		// ScaleSetPriority:       "",
	}

	zones := zones.ExpandUntyped(raw["zones"].(*schema.Set).List())
	if len(zones) > 0 {
		profile.AvailabilityZones = &zones
	}

	if maxPods := int64(raw["max_pods"].(int)); maxPods > 0 {
		profile.MaxPods = pointer.To(maxPods)
	}

	if prefixID := raw["node_public_ip_prefix_id"].(string); prefixID != "" {
		profile.NodePublicIPPrefixID = pointer.To(prefixID)
	}

	if osDiskSizeGB := int64(raw["os_disk_size_gb"].(int)); osDiskSizeGB > 0 {
		profile.OsDiskSizeGB = pointer.To(osDiskSizeGB)
	}

	profile.OsDiskType = pointer.To(managedclusters.OSDiskTypeManaged)
	if osDiskType := raw["os_disk_type"].(string); osDiskType != "" {
		profile.OsDiskType = pointer.ToEnum[managedclusters.OSDiskType](osDiskType)
	}

	if osSku := raw["os_sku"].(string); osSku != "" {
		profile.OsSKU = pointer.ToEnum[managedclusters.OSSKU](osSku)
	}

	if podSubnetID := raw["pod_subnet_id"].(string); podSubnetID != "" {
		profile.PodSubnetID = pointer.To(podSubnetID)
	}

	profile.ScaleDownMode = pointer.To(managedclusters.ScaleDownModeDelete)
	if scaleDownMode := raw["scale_down_mode"].(string); scaleDownMode != "" {
		profile.ScaleDownMode = pointer.ToEnum[managedclusters.ScaleDownMode](scaleDownMode)
	}

	if snapshotId := raw["snapshot_id"].(string); snapshotId != "" {
		profile.CreationData = &managedclusters.CreationData{
			SourceResourceId: pointer.To(snapshotId),
		}
	}

	if ultraSSDEnabled, ok := raw["ultra_ssd_enabled"]; ok {
		profile.EnableUltraSSD = pointer.To(ultraSSDEnabled.(bool))
	}

	if vnetSubnetID := raw["vnet_subnet_id"].(string); vnetSubnetID != "" {
		profile.VnetSubnetID = pointer.To(vnetSubnetID)
	}

	if hostGroupID := raw["host_group_id"].(string); hostGroupID != "" {
		profile.HostGroupID = pointer.To(hostGroupID)
	}

	if orchestratorVersion := raw["orchestrator_version"].(string); orchestratorVersion != "" {
		profile.OrchestratorVersion = pointer.To(orchestratorVersion)
	}

	if proximityPlacementGroupId := raw["proximity_placement_group_id"].(string); proximityPlacementGroupId != "" {
		profile.ProximityPlacementGroupID = pointer.To(proximityPlacementGroupId)
	}

	if workloadRunTime := raw["workload_runtime"].(string); workloadRunTime != "" {
		profile.WorkloadRuntime = pointer.ToEnum[managedclusters.WorkloadRuntime](workloadRunTime)
	}

	if capacityReservationGroupId := raw["capacity_reservation_group_id"].(string); capacityReservationGroupId != "" {
		profile.CapacityReservationGroupID = pointer.To(capacityReservationGroupId)
	}

	if gpuInstanceProfile := raw["gpu_instance"].(string); gpuInstanceProfile != "" {
		profile.GpuInstanceProfile = pointer.ToEnum[managedclusters.GPUInstanceProfile](gpuInstanceProfile)
	}

	if gpuDriver := raw["gpu_driver"].(string); gpuDriver != "" {
		profile.GpuProfile = &managedclusters.GPUProfile{
			Driver: pointer.ToEnum[managedclusters.GPUDriver](gpuDriver),
		}
	}

	count := raw["node_count"].(int)
	maxCount := raw["max_count"].(int)
	minCount := raw["min_count"].(int)

	// Count must always be set (see #6094), RP behaviour has changed
	// since the API version upgrade in v2.1.0 making Count required
	// for all create/update requests
	profile.Count = pointer.To(int64(count))

	if enableAutoScaling {
		// if Count has not been set use min count
		if count == 0 {
			count = minCount
			profile.Count = pointer.To(int64(count))
		}

		// Count must be set for the initial creation when using AutoScaling but cannot be updated
		if d.HasChange("default_node_pool.0.node_count") && !d.IsNewResource() {
			return nil, errors.New("cannot change `node_count` when `auto_scaling_enabled` is set to `true`")
		}

		if maxCount > 0 {
			profile.MaxCount = pointer.To(int64(maxCount))

			if maxCount < count && d.IsNewResource() {
				return nil, fmt.Errorf("`node_count`(%d) must be equal to or less than `max_count`(%d) when `auto_scaling_enabled` is set to `true`", count, maxCount)
			}
		} else {
			return nil, errors.New("`max_count` must be configured when `auto_scaling_enabled` is set to `true`")
		}

		if minCount > 0 {
			profile.MinCount = pointer.To(int64(minCount))

			if minCount > count && d.IsNewResource() {
				return nil, fmt.Errorf("`node_count`(%d) must be equal to or greater than `min_count`(%d) when `auto_scaling_enabled` is set to `true`", count, minCount)
			}
		} else {
			return nil, errors.New("`min_count` must be configured when `auto_scaling_enabled` is set to `true`")
		}

		if minCount > maxCount {
			return nil, errors.New("`max_count` must be >= `min_count`")
		}
	} else if minCount > 0 || maxCount > 0 {
		return nil, fmt.Errorf("`max_count`(%d) and `min_count`(%d) must be set to `null` when `auto_scaling_enabled` is set to `false`", maxCount, minCount)
	}

	if kubeletConfig := raw["kubelet_config"].([]any); len(kubeletConfig) > 0 {
		profile.KubeletConfig = ExpandClusterNodePoolKubeletConfig(kubeletConfig)
	}

	if linuxOSConfig := raw["linux_os_config"].([]any); len(linuxOSConfig) > 0 {
		linuxOSConfig, err := ExpandClusterNodePoolLinuxOSConfig(linuxOSConfig)
		if err != nil {
			return nil, err
		}
		profile.LinuxOSConfig = linuxOSConfig
	}

	localDNSProfileRaw := raw["local_dns"].([]any)
	if len(localDNSProfileRaw) > 0 || d.HasChange("default_node_pool.0.local_dns") {
		profile.LocalDNSProfile = expandClusterNodePoolLocalDNSProfile(localDNSProfileRaw)
	}

	if networkProfile := raw["node_network_profile"].([]any); len(networkProfile) > 0 {
		profile.NetworkProfile = ExpandClusterPoolNetworkProfile(networkProfile)
	}

	if securityProfile := raw["security"].([]any); len(securityProfile) > 0 {
		profile.SecurityProfile = expandManagedClusterAgentPoolSecurityProfile(securityProfile)
	}

	return &[]managedclusters.ManagedClusterAgentPoolProfile{
		profile,
	}, nil
}

func ExpandClusterNodePoolKubeletConfig(input []any) *managedclusters.KubeletConfig {
	if len(input) == 0 || input[0] == nil {
		return nil
	}

	raw := input[0].(map[string]any)
	result := &managedclusters.KubeletConfig{
		CpuCfsQuota: pointer.To(raw["cpu_cfs_quota_enabled"].(bool)),
		// must be false, otherwise the backend will report error: CustomKubeletConfig.FailSwapOn must be set to false to enable swap file on nodes.
		FailSwapOn:           pointer.To(false),
		AllowedUnsafeSysctls: pluginsdk.ExpandStringSlice(raw["allowed_unsafe_sysctls"].(*pluginsdk.Set).List()),
	}

	if v := raw["cpu_manager_policy"].(string); v != "" {
		result.CpuManagerPolicy = pointer.To(v)
	}
	if v := raw["cpu_cfs_quota_period"].(string); v != "" {
		result.CpuCfsQuotaPeriod = pointer.To(v)
	}
	if v := raw["image_gc_high_threshold"].(int); v != 0 {
		result.ImageGcHighThreshold = pointer.To(int64(v))
	}
	if v := raw["image_gc_low_threshold"].(int); v != 0 {
		result.ImageGcLowThreshold = pointer.To(int64(v))
	}
	if v := raw["topology_manager_policy"].(string); v != "" {
		result.TopologyManagerPolicy = pointer.To(v)
	}
	if v := raw["container_log_max_size_mb"].(int); v != 0 {
		result.ContainerLogMaxSizeMB = pointer.To(int64(v))
	}
	if v := raw["container_log_max_files"].(int); v != 0 {
		result.ContainerLogMaxFiles = pointer.To(int64(v))
	}
	if v := raw["pod_max_pid"].(int); v != 0 {
		result.PodMaxPids = pointer.To(int64(v))
	}

	return result
}

func ExpandClusterNodePoolLinuxOSConfig(input []any) (*managedclusters.LinuxOSConfig, error) {
	if len(input) == 0 || input[0] == nil {
		return nil, nil
	}
	raw := input[0].(map[string]any)
	sysctlConfig, err := ExpandClusterNodePoolSysctlConfig(raw["sysctl_config"].([]any))
	if err != nil {
		return nil, err
	}

	result := &managedclusters.LinuxOSConfig{
		Sysctls: sysctlConfig,
	}

	if v := raw["transparent_huge_page"].(string); v != "" {
		result.TransparentHugePageEnabled = pointer.To(v)
	}

	if v := raw["transparent_huge_page_defrag"].(string); v != "" {
		result.TransparentHugePageDefrag = pointer.To(v)
	}
	if v, ok := raw["swap_file_size_mb"]; ok && v.(int) != 0 {
		result.SwapFileSizeMB = pointer.To(int64(v.(int)))
	}
	return result, nil
}

func expandClusterNodePoolLocalDNSProfile(input []any) *managedclusters.LocalDNSProfile {
	if len(input) == 0 || input[0] == nil {
		return &managedclusters.LocalDNSProfile{
			Mode: pointer.To(managedclusters.LocalDNSModeDisabled),
		}
	}

	raw := input[0].(map[string]any)
	profile := &managedclusters.LocalDNSProfile{}

	profile.Mode = pointer.ToEnum[managedclusters.LocalDNSMode](raw["mode"].(string))

	if v, ok := raw["kube_dns_override"].(*pluginsdk.Set); ok && v.Len() > 0 {
		overrides := make(map[string]managedclusters.LocalDNSOverride)
		for _, item := range v.List() {
			overrideData := item.(map[string]any)
			overrides[overrideData["domain"].(string)] = expandClusterNodePoolLocalDNSOverride(overrideData)
		}
		profile.KubeDNSOverrides = &overrides
	}

	if v, ok := raw["virtual_network_dns_override"].(*pluginsdk.Set); ok && v.Len() > 0 {
		overrides := make(map[string]managedclusters.LocalDNSOverride)
		for _, item := range v.List() {
			overrideData := item.(map[string]any)
			overrides[overrideData["domain"].(string)] = expandClusterNodePoolLocalDNSOverride(overrideData)
		}
		profile.VnetDNSOverrides = &overrides
	}

	return profile
}

func expandClusterNodePoolLocalDNSOverride(raw map[string]any) managedclusters.LocalDNSOverride {
	var override managedclusters.LocalDNSOverride

	if v, ok := raw["cache_duration_in_seconds"].(int); ok {
		override.CacheDurationInSeconds = pointer.To(int64(v))
	}
	if v, ok := raw["forward_destination"].(string); ok && v != "" {
		override.ForwardDestination = pointer.ToEnum[managedclusters.LocalDNSForwardDestination](v)
	}
	if v, ok := raw["forward_policy"].(string); ok && v != "" {
		override.ForwardPolicy = pointer.ToEnum[managedclusters.LocalDNSForwardPolicy](v)
	}
	if v, ok := raw["maximum_concurrent"].(int); ok {
		override.MaxConcurrent = pointer.To(int64(v))
	}
	if v, ok := raw["protocol"].(string); ok && v != "" {
		override.Protocol = pointer.ToEnum[managedclusters.LocalDNSProtocol](v)
	}
	if v, ok := raw["query_logging"].(string); ok && v != "" {
		override.QueryLogging = pointer.ToEnum[managedclusters.LocalDNSQueryLogging](v)
	}
	if v, ok := raw["serve_stale"].(string); ok && v != "" {
		override.ServeStale = pointer.ToEnum[managedclusters.LocalDNSServeStale](v)
	}
	if v, ok := raw["serve_stale_duration_in_seconds"].(int); ok {
		override.ServeStaleDurationInSeconds = pointer.To(int64(v))
	}

	return override
}

func ExpandClusterNodePoolSysctlConfig(input []any) (*managedclusters.SysctlConfig, error) {
	if len(input) == 0 || input[0] == nil {
		return nil, nil
	}
	raw := input[0].(map[string]any)
	result := &managedclusters.SysctlConfig{
		NetIPv4TcpTwReuse: pointer.To(raw["net_ipv4_tcp_tw_reuse"].(bool)),
	}
	if v := raw["net_core_somaxconn"].(int); v != 0 {
		result.NetCoreSomaxconn = pointer.To(int64(v))
	}
	if v := raw["net_core_netdev_max_backlog"].(int); v != 0 {
		result.NetCoreNetdevMaxBacklog = pointer.To(int64(v))
	}
	if v := raw["net_core_rmem_default"].(int); v != 0 {
		result.NetCoreRmemDefault = pointer.To(int64(v))
	}
	if v := raw["net_core_rmem_max"].(int); v != 0 {
		result.NetCoreRmemMax = pointer.To(int64(v))
	}
	if v := raw["net_core_wmem_default"].(int); v != 0 {
		result.NetCoreWmemDefault = pointer.To(int64(v))
	}
	if v := raw["net_core_wmem_max"].(int); v != 0 {
		result.NetCoreWmemMax = pointer.To(int64(v))
	}
	if v := raw["net_core_optmem_max"].(int); v != 0 {
		result.NetCoreOptmemMax = pointer.To(int64(v))
	}
	if v := raw["net_ipv4_tcp_max_syn_backlog"].(int); v != 0 {
		result.NetIPv4TcpMaxSynBacklog = pointer.To(int64(v))
	}
	if v := raw["net_ipv4_tcp_max_tw_buckets"].(int); v != 0 {
		result.NetIPv4TcpMaxTwBuckets = pointer.To(int64(v))
	}
	if v := raw["net_ipv4_tcp_fin_timeout"].(int); v != 0 {
		result.NetIPv4TcpFinTimeout = pointer.To(int64(v))
	}
	if v := raw["net_ipv4_tcp_keepalive_time"].(int); v != 0 {
		result.NetIPv4TcpKeepaliveTime = pointer.To(int64(v))
	}
	if v := raw["net_ipv4_tcp_keepalive_probes"].(int); v != 0 {
		result.NetIPv4TcpKeepaliveProbes = pointer.To(int64(v))
	}
	if v := raw["net_ipv4_tcp_keepalive_intvl"].(int); v != 0 {
		result.NetIPv4TcpkeepaliveIntvl = pointer.To(int64(v))
	}
	netIpv4IPLocalPortRangeMin := raw["net_ipv4_ip_local_port_range_min"].(int)
	netIpv4IPLocalPortRangeMax := raw["net_ipv4_ip_local_port_range_max"].(int)
	if (netIpv4IPLocalPortRangeMin != 0 && netIpv4IPLocalPortRangeMax == 0) || (netIpv4IPLocalPortRangeMin == 0 && netIpv4IPLocalPortRangeMax != 0) {
		return nil, errors.New("`net_ipv4_ip_local_port_range_min` and `net_ipv4_ip_local_port_range_max` should both be set or unset")
	}
	if netIpv4IPLocalPortRangeMin > netIpv4IPLocalPortRangeMax {
		return nil, errors.New("`net_ipv4_ip_local_port_range_min` should be no larger than `net_ipv4_ip_local_port_range_max`")
	}
	if netIpv4IPLocalPortRangeMin != 0 && netIpv4IPLocalPortRangeMax != 0 {
		result.NetIPv4IPLocalPortRange = pointer.To(fmt.Sprintf("%d %d", netIpv4IPLocalPortRangeMin, netIpv4IPLocalPortRangeMax))
	}
	if v := raw["net_ipv4_neigh_default_gc_thresh1"].(int); v != 0 {
		result.NetIPv4NeighDefaultGcThresh1 = pointer.To(int64(v))
	}
	if v := raw["net_ipv4_neigh_default_gc_thresh2"].(int); v != 0 {
		result.NetIPv4NeighDefaultGcThresh2 = pointer.To(int64(v))
	}
	if v := raw["net_ipv4_neigh_default_gc_thresh3"].(int); v != 0 {
		result.NetIPv4NeighDefaultGcThresh3 = pointer.To(int64(v))
	}
	if v := raw["net_netfilter_nf_conntrack_max"].(int); v != 0 {
		result.NetNetfilterNfConntrackMax = pointer.To(int64(v))
	}
	if v := raw["net_netfilter_nf_conntrack_buckets"].(int); v != 0 {
		result.NetNetfilterNfConntrackBuckets = pointer.To(int64(v))
	}
	if v := raw["fs_aio_max_nr"].(int); v != 0 {
		result.FsAioMaxNr = pointer.To(int64(v))
	}
	if v := raw["fs_inotify_max_user_watches"].(int); v != 0 {
		result.FsInotifyMaxUserWatches = pointer.To(int64(v))
	}
	if v := raw["fs_file_max"].(int); v != 0 {
		result.FsFileMax = pointer.To(int64(v))
	}
	if v := raw["fs_nr_open"].(int); v != 0 {
		result.FsNrOpen = pointer.To(int64(v))
	}
	if v := raw["kernel_threads_max"].(int); v != 0 {
		result.KernelThreadsMax = pointer.To(int64(v))
	}
	if v := raw["vm_max_map_count"].(int); v != 0 {
		result.VMMaxMapCount = pointer.To(int64(v))
	}
	if v := raw["vm_swappiness"].(int); v != 0 {
		result.VMSwappiness = pointer.To(int64(v))
	}
	if v := raw["vm_vfs_cache_pressure"].(int); v != 0 {
		result.VMVfsCachePressure = pointer.To(int64(v))
	}
	return result, nil
}

func FlattenDefaultNodePool(input *[]managedclusters.ManagedClusterAgentPoolProfile, d *pluginsdk.ResourceData) (*[]any, error) {
	if input == nil {
		return &[]any{}, nil
	}

	agentPool, err := FindDefaultNodePool(input, d)
	if err != nil {
		return nil, err
	}

	count := 0
	if agentPool.Count != nil {
		count = int(*agentPool.Count)
	}

	enableUltraSSD := pointer.From(agentPool.EnableUltraSSD)

	enableAutoScaling := pointer.From(agentPool.EnableAutoScaling)

	enableFIPS := pointer.From(agentPool.EnableFIPS)

	enableNodePublicIP := pointer.From(agentPool.EnableNodePublicIP)

	enableHostEncryption := pointer.From(agentPool.EnableEncryptionAtHost)

	gpuInstanceProfile := ""
	if agentPool.GpuInstanceProfile != nil {
		gpuInstanceProfile = string(*agentPool.GpuInstanceProfile)
	}

	gpuDriver := ""
	if agentPool.GpuProfile != nil {
		gpuDriver = pointer.FromEnum(agentPool.GpuProfile.Driver)
	}

	maxCount := 0
	if agentPool.MaxCount != nil {
		maxCount = int(*agentPool.MaxCount)
	}

	maxPods := 0
	if agentPool.MaxPods != nil {
		maxPods = int(*agentPool.MaxPods)
	}

	minCount := 0
	if agentPool.MinCount != nil {
		minCount = int(*agentPool.MinCount)
	}

	name := agentPool.Name

	// we pull this from the config, since the temporary node pool for cycling the system node pool won't exist if the operation is successful
	temporaryName := d.Get("default_node_pool.0.temporary_name_for_rotation").(string)

	var nodeLabels map[string]string
	if agentPool.NodeLabels != nil {
		nodeLabels = make(map[string]string)
		maps.Copy(nodeLabels, *agentPool.NodeLabels)
	}

	nodePublicIPPrefixID := pointer.From(agentPool.NodePublicIPPrefixID)

	criticalAddonsEnabled := false
	if agentPool.NodeTaints != nil {
		for _, taint := range *agentPool.NodeTaints {
			if strings.EqualFold(taint, "CriticalAddonsOnly=true:NoSchedule") {
				criticalAddonsEnabled = true
			}
		}
	}

	osDiskSizeGB := 0
	if agentPool.OsDiskSizeGB != nil {
		osDiskSizeGB = int(*agentPool.OsDiskSizeGB)
	}

	osDiskType := managedclusters.OSDiskTypeManaged
	if agentPool.OsDiskType != nil {
		osDiskType = *agentPool.OsDiskType
	}

	podSubnetId := pointer.From(agentPool.PodSubnetID)

	vnetSubnetId := pointer.From(agentPool.VnetSubnetID)

	hostGroupID := pointer.From(agentPool.HostGroupID)

	orchestratorVersion := ""
	// NOTE: workaround for migration from 2022-01-02-preview (<3.12.0) to 2022-03-02-preview (>=3.12.0). Before terraform apply is run against the new API, Azure will respond only with currentOrchestratorVersion, orchestratorVersion will be absent. More details: https://github.com/hashicorp/terraform-provider-azurerm/issues/17833#issuecomment-1227583353
	if agentPool.OrchestratorVersion != nil {
		orchestratorVersion = *agentPool.OrchestratorVersion
	} else if agentPool.CurrentOrchestratorVersion != nil {
		orchestratorVersion = *agentPool.CurrentOrchestratorVersion
	}

	proximityPlacementGroupId := pointer.From(agentPool.ProximityPlacementGroupID)

	scaleDownMode := managedclusters.ScaleDownModeDelete
	if agentPool.ScaleDownMode != nil {
		scaleDownMode = *agentPool.ScaleDownMode
	}

	snapshotId := ""
	if agentPool.CreationData != nil && agentPool.CreationData.SourceResourceId != nil {
		id, err := snapshots.ParseSnapshotIDInsensitively(*agentPool.CreationData.SourceResourceId)
		if err != nil {
			return nil, err
		}
		snapshotId = id.ID()
	}

	vmSize := pointer.From(agentPool.VMSize)
	capacityReservationGroupId := pointer.From(agentPool.CapacityReservationGroupID)

	workloadRunTime := ""
	if agentPool.WorkloadRuntime != nil {
		workloadRunTime = string(*agentPool.WorkloadRuntime)
	}

	kubeletDiskType := ""
	if agentPool.KubeletDiskType != nil {
		kubeletDiskType = string(*agentPool.KubeletDiskType)
	}

	osSKU := ""
	if agentPool.OsSKU != nil {
		osSKU = string(*agentPool.OsSKU)
	}

	agentPoolType := ""
	if agentPool.Type != nil {
		agentPoolType = string(*agentPool.Type)
	}

	upgradeSettings := FlattenClusterNodePoolUpgradeSettings(agentPool.UpgradeSettings)
	linuxOSConfig, err := FlattenClusterNodePoolLinuxOSConfig(agentPool.LinuxOSConfig)
	if err != nil {
		return nil, err
	}

	networkProfile := FlattenClusterPoolNetworkProfile(agentPool.NetworkProfile)
	securityProfile := flattenManagedClusterAgentPoolSecurityProfile(agentPool.SecurityProfile)

	out := map[string]any{
		"auto_scaling_enabled":          enableAutoScaling,
		"fips_enabled":                  enableFIPS,
		"gpu_instance":                  gpuInstanceProfile,
		"gpu_driver":                    gpuDriver,
		"host_encryption_enabled":       enableHostEncryption,
		"host_group_id":                 hostGroupID,
		"kubelet_disk_type":             kubeletDiskType,
		"max_count":                     maxCount,
		"max_pods":                      maxPods,
		"min_count":                     minCount,
		"name":                          name,
		"node_count":                    count,
		"node_labels":                   nodeLabels,
		"node_network_profile":          networkProfile,
		"node_public_ip_enabled":        enableNodePublicIP,
		"node_public_ip_prefix_id":      nodePublicIPPrefixID,
		"os_disk_size_gb":               osDiskSizeGB,
		"os_disk_type":                  string(osDiskType),
		"os_sku":                        osSKU,
		"scale_down_mode":               string(scaleDownMode),
		"snapshot_id":                   snapshotId,
		"tags":                          tags.Flatten(agentPool.Tags),
		"temporary_name_for_rotation":   temporaryName,
		"type":                          agentPoolType,
		"ultra_ssd_enabled":             enableUltraSSD,
		"vm_size":                       vmSize,
		"workload_runtime":              workloadRunTime,
		"pod_subnet_id":                 podSubnetId,
		"orchestrator_version":          orchestratorVersion,
		"proximity_placement_group_id":  proximityPlacementGroupId,
		"upgrade_settings":              upgradeSettings,
		"vnet_subnet_id":                vnetSubnetId,
		"only_critical_addons_enabled":  criticalAddonsEnabled,
		"local_dns":                     flattenClusterNodePoolLocalDNSProfile(agentPool.LocalDNSProfile),
		"kubelet_config":                FlattenClusterNodePoolKubeletConfig(agentPool.KubeletConfig),
		"linux_os_config":               linuxOSConfig,
		"zones":                         zones.FlattenUntyped(agentPool.AvailabilityZones),
		"capacity_reservation_group_id": capacityReservationGroupId,
		"security":                      securityProfile,
	}

	return &[]any{
		out,
	}, nil
}

func flattenClusterNodePoolLocalDNSProfile(input *managedclusters.LocalDNSProfile) []any {
	if input == nil || pointer.From(input.Mode) == managedclusters.LocalDNSModeDisabled {
		return []any{}
	}

	values := make(map[string]any)

	values["mode"] = pointer.FromEnum(input.Mode)

	if input.KubeDNSOverrides != nil && len(*input.KubeDNSOverrides) > 0 {
		overrides := make([]any, 0, len(*input.KubeDNSOverrides))
		for k, v := range *input.KubeDNSOverrides {
			overrideMap := flattenClusterNodePoolLocalDNSOverride(v)
			overrideMap["domain"] = k
			overrides = append(overrides, overrideMap)
		}
		values["kube_dns_override"] = pluginsdk.NewSet(LocalDNSOverrideSetHash, overrides)
	}

	if input.VnetDNSOverrides != nil && len(*input.VnetDNSOverrides) > 0 {
		overrides := make([]any, 0, len(*input.VnetDNSOverrides))
		for k, v := range *input.VnetDNSOverrides {
			overrideMap := flattenClusterNodePoolLocalDNSOverride(v)
			overrideMap["domain"] = k
			overrides = append(overrides, overrideMap)
		}
		values["virtual_network_dns_override"] = pluginsdk.NewSet(LocalDNSOverrideSetHash, overrides)
	}

	return []any{values}
}

func flattenClusterNodePoolLocalDNSOverride(v managedclusters.LocalDNSOverride) map[string]any {
	return map[string]any{
		"cache_duration_in_seconds":       int(pointer.From(v.CacheDurationInSeconds)),
		"forward_destination":             pointer.FromEnum(v.ForwardDestination),
		"forward_policy":                  pointer.FromEnum(v.ForwardPolicy),
		"maximum_concurrent":              int(pointer.From(v.MaxConcurrent)),
		"protocol":                        pointer.FromEnum(v.Protocol),
		"query_logging":                   pointer.FromEnum(v.QueryLogging),
		"serve_stale":                     pointer.FromEnum(v.ServeStale),
		"serve_stale_duration_in_seconds": int(pointer.From(v.ServeStaleDurationInSeconds)),
	}
}

func FlattenClusterNodePoolUpgradeSettings(input *managedclusters.AgentPoolUpgradeSettings) []any {
	if input == nil || (input.MaxSurge == nil && input.DrainTimeoutInMinutes == nil && input.NodeSoakDurationInMinutes == nil && input.UndrainableNodeBehavior == nil) {
		return []any{}
	}

	values := make(map[string]any)

	if input.MaxSurge != nil && *input.MaxSurge != "" {
		values["max_surge"] = *input.MaxSurge
	}

	if input.DrainTimeoutInMinutes != nil {
		values["drain_timeout_in_minutes"] = *input.DrainTimeoutInMinutes
	}

	if input.NodeSoakDurationInMinutes != nil {
		values["node_soak_duration_in_minutes"] = *input.NodeSoakDurationInMinutes
	}

	if input.UndrainableNodeBehavior != nil && *input.UndrainableNodeBehavior != "" {
		values["undrainable_node_behavior"] = string(*input.UndrainableNodeBehavior)
	}

	return []any{values}
}

func FlattenClusterNodePoolKubeletConfig(input *managedclusters.KubeletConfig) []any {
	if input == nil {
		return []any{}
	}

	var cpuManagerPolicy, cpuCfsQuotaPeriod, topologyManagerPolicy string
	var cpuCfsQuotaEnabled bool
	var imageGcHighThreshold, imageGcLowThreshold, containerLogMaxSizeMB, containerLogMaxFiles, podMaxPids int

	if input.CpuManagerPolicy != nil {
		cpuManagerPolicy = *input.CpuManagerPolicy
	}
	if input.CpuCfsQuota != nil {
		cpuCfsQuotaEnabled = *input.CpuCfsQuota
	}
	if input.CpuCfsQuotaPeriod != nil {
		cpuCfsQuotaPeriod = *input.CpuCfsQuotaPeriod
	}
	if input.ImageGcHighThreshold != nil {
		imageGcHighThreshold = int(*input.ImageGcHighThreshold)
	}
	if input.ImageGcLowThreshold != nil {
		imageGcLowThreshold = int(*input.ImageGcLowThreshold)
	}
	if input.TopologyManagerPolicy != nil {
		topologyManagerPolicy = *input.TopologyManagerPolicy
	}
	if input.ContainerLogMaxSizeMB != nil {
		containerLogMaxSizeMB = int(*input.ContainerLogMaxSizeMB)
	}
	if input.ContainerLogMaxFiles != nil {
		containerLogMaxFiles = int(*input.ContainerLogMaxFiles)
	}
	if input.PodMaxPids != nil {
		podMaxPids = int(*input.PodMaxPids)
	}

	return []any{
		map[string]any{
			"cpu_manager_policy":        cpuManagerPolicy,
			"cpu_cfs_quota_enabled":     cpuCfsQuotaEnabled,
			"cpu_cfs_quota_period":      cpuCfsQuotaPeriod,
			"image_gc_high_threshold":   imageGcHighThreshold,
			"image_gc_low_threshold":    imageGcLowThreshold,
			"topology_manager_policy":   topologyManagerPolicy,
			"allowed_unsafe_sysctls":    pluginsdk.FlattenSlice(input.AllowedUnsafeSysctls),
			"container_log_max_size_mb": containerLogMaxSizeMB,
			"container_log_max_files":   containerLogMaxFiles,
			"pod_max_pid":               podMaxPids,
		},
	}
}

func FlattenAgentPoolKubeletConfig(input *agentpools.KubeletConfig) []any {
	if input == nil {
		return []any{}
	}

	var cpuManagerPolicy, cpuCfsQuotaPeriod, topologyManagerPolicy string
	var cpuCfsQuotaEnabled bool
	var imageGcHighThreshold, imageGcLowThreshold, containerLogMaxSizeMB, containerLogMaxFiles, podMaxPids int

	if input.CpuManagerPolicy != nil {
		cpuManagerPolicy = *input.CpuManagerPolicy
	}
	if input.CpuCfsQuota != nil {
		cpuCfsQuotaEnabled = *input.CpuCfsQuota
	}
	if input.CpuCfsQuotaPeriod != nil {
		cpuCfsQuotaPeriod = *input.CpuCfsQuotaPeriod
	}
	if input.ImageGcHighThreshold != nil {
		imageGcHighThreshold = int(*input.ImageGcHighThreshold)
	}
	if input.ImageGcLowThreshold != nil {
		imageGcLowThreshold = int(*input.ImageGcLowThreshold)
	}
	if input.TopologyManagerPolicy != nil {
		topologyManagerPolicy = *input.TopologyManagerPolicy
	}
	if input.ContainerLogMaxSizeMB != nil {
		containerLogMaxSizeMB = int(*input.ContainerLogMaxSizeMB)
	}
	if input.ContainerLogMaxFiles != nil {
		containerLogMaxFiles = int(*input.ContainerLogMaxFiles)
	}
	if input.PodMaxPids != nil {
		podMaxPids = int(*input.PodMaxPids)
	}

	return []any{
		map[string]any{
			"cpu_manager_policy":        cpuManagerPolicy,
			"cpu_cfs_quota_enabled":     cpuCfsQuotaEnabled,
			"cpu_cfs_quota_period":      cpuCfsQuotaPeriod,
			"image_gc_high_threshold":   imageGcHighThreshold,
			"image_gc_low_threshold":    imageGcLowThreshold,
			"topology_manager_policy":   topologyManagerPolicy,
			"allowed_unsafe_sysctls":    pluginsdk.FlattenSlice(input.AllowedUnsafeSysctls),
			"container_log_max_size_mb": containerLogMaxSizeMB,
			"container_log_max_files":   containerLogMaxFiles,
			"pod_max_pid":               podMaxPids,
		},
	}
}

func FlattenClusterNodePoolLinuxOSConfig(input *managedclusters.LinuxOSConfig) ([]any, error) {
	if input == nil {
		return make([]any, 0), nil
	}

	var swapFileSizeMB int
	if input.SwapFileSizeMB != nil {
		swapFileSizeMB = int(*input.SwapFileSizeMB)
	}
	transparentHugePageDefrag := pointer.From(input.TransparentHugePageDefrag)
	transparentHugePageEnabled := pointer.From(input.TransparentHugePageEnabled)
	sysctlConfig, err := FlattenClusterNodePoolSysctlConfig(input.Sysctls)
	if err != nil {
		return nil, err
	}

	config := []any{
		map[string]any{
			"swap_file_size_mb":            swapFileSizeMB,
			"sysctl_config":                sysctlConfig,
			"transparent_huge_page_defrag": transparentHugePageDefrag,
			"transparent_huge_page":        transparentHugePageEnabled,
		},
	}

	return config, nil
}

func FlattenClusterNodePoolSysctlConfig(input *managedclusters.SysctlConfig) ([]any, error) {
	if input == nil {
		return make([]any, 0), nil
	}

	var fsAioMaxNr int
	if input.FsAioMaxNr != nil {
		fsAioMaxNr = int(*input.FsAioMaxNr)
	}
	var fsFileMax int
	if input.FsFileMax != nil {
		fsFileMax = int(*input.FsFileMax)
	}
	var fsInotifyMaxUserWatches int
	if input.FsInotifyMaxUserWatches != nil {
		fsInotifyMaxUserWatches = int(*input.FsInotifyMaxUserWatches)
	}
	var fsNrOpen int
	if input.FsNrOpen != nil {
		fsNrOpen = int(*input.FsNrOpen)
	}
	var kernelThreadsMax int
	if input.KernelThreadsMax != nil {
		kernelThreadsMax = int(*input.KernelThreadsMax)
	}
	var netCoreNetdevMaxBacklog int
	if input.NetCoreNetdevMaxBacklog != nil {
		netCoreNetdevMaxBacklog = int(*input.NetCoreNetdevMaxBacklog)
	}
	var netCoreOptmemMax int
	if input.NetCoreOptmemMax != nil {
		netCoreOptmemMax = int(*input.NetCoreOptmemMax)
	}
	var netCoreRmemDefault int
	if input.NetCoreRmemDefault != nil {
		netCoreRmemDefault = int(*input.NetCoreRmemDefault)
	}
	var netCoreRmemMax int
	if input.NetCoreRmemMax != nil {
		netCoreRmemMax = int(*input.NetCoreRmemMax)
	}
	var netCoreSomaxconn int
	if input.NetCoreSomaxconn != nil {
		netCoreSomaxconn = int(*input.NetCoreSomaxconn)
	}
	var netCoreWmemDefault int
	if input.NetCoreWmemDefault != nil {
		netCoreWmemDefault = int(*input.NetCoreWmemDefault)
	}
	var netCoreWmemMax int
	if input.NetCoreWmemMax != nil {
		netCoreWmemMax = int(*input.NetCoreWmemMax)
	}
	var netIpv4IpLocalPortRangeMin, netIpv4IpLocalPortRangeMax int
	if input.NetIPv4IPLocalPortRange != nil {
		arr := regexp.MustCompile("[ \t]+").Split(*input.NetIPv4IPLocalPortRange, -1)
		if len(arr) != 2 {
			return nil, fmt.Errorf("parsing `NetIPv4IPLocalPortRange` %s", *input.NetIPv4IPLocalPortRange)
		}
		var err error
		netIpv4IpLocalPortRangeMin, err = strconv.Atoi(arr[0])
		if err != nil {
			return nil, err
		}
		netIpv4IpLocalPortRangeMax, err = strconv.Atoi(arr[1])
		if err != nil {
			return nil, err
		}
	}
	var netIpv4NeighDefaultGcThresh1 int
	if input.NetIPv4NeighDefaultGcThresh1 != nil {
		netIpv4NeighDefaultGcThresh1 = int(*input.NetIPv4NeighDefaultGcThresh1)
	}
	var netIpv4NeighDefaultGcThresh2 int
	if input.NetIPv4NeighDefaultGcThresh2 != nil {
		netIpv4NeighDefaultGcThresh2 = int(*input.NetIPv4NeighDefaultGcThresh2)
	}
	var netIpv4NeighDefaultGcThresh3 int
	if input.NetIPv4NeighDefaultGcThresh3 != nil {
		netIpv4NeighDefaultGcThresh3 = int(*input.NetIPv4NeighDefaultGcThresh3)
	}
	var netIpv4TcpFinTimeout int
	if input.NetIPv4TcpFinTimeout != nil {
		netIpv4TcpFinTimeout = int(*input.NetIPv4TcpFinTimeout)
	}
	var netIpv4TcpkeepaliveIntvl int
	if input.NetIPv4TcpkeepaliveIntvl != nil {
		netIpv4TcpkeepaliveIntvl = int(*input.NetIPv4TcpkeepaliveIntvl)
	}
	var netIpv4TcpKeepaliveProbes int
	if input.NetIPv4TcpKeepaliveProbes != nil {
		netIpv4TcpKeepaliveProbes = int(*input.NetIPv4TcpKeepaliveProbes)
	}
	var netIpv4TcpKeepaliveTime int
	if input.NetIPv4TcpKeepaliveTime != nil {
		netIpv4TcpKeepaliveTime = int(*input.NetIPv4TcpKeepaliveTime)
	}
	var netIpv4TcpMaxSynBacklog int
	if input.NetIPv4TcpMaxSynBacklog != nil {
		netIpv4TcpMaxSynBacklog = int(*input.NetIPv4TcpMaxSynBacklog)
	}
	var netIpv4TcpMaxTwBuckets int
	if input.NetIPv4TcpMaxTwBuckets != nil {
		netIpv4TcpMaxTwBuckets = int(*input.NetIPv4TcpMaxTwBuckets)
	}
	netIpv4TcpTwReuse := pointer.From(input.NetIPv4TcpTwReuse)
	var netNetfilterNfConntrackBuckets int
	if input.NetNetfilterNfConntrackBuckets != nil {
		netNetfilterNfConntrackBuckets = int(*input.NetNetfilterNfConntrackBuckets)
	}
	var netNetfilterNfConntrackMax int
	if input.NetNetfilterNfConntrackMax != nil {
		netNetfilterNfConntrackMax = int(*input.NetNetfilterNfConntrackMax)
	}
	var vmMaxMapCount int
	if input.VMMaxMapCount != nil {
		vmMaxMapCount = int(*input.VMMaxMapCount)
	}
	var vmSwappiness int
	if input.VMSwappiness != nil {
		vmSwappiness = int(*input.VMSwappiness)
	}
	var vmVfsCachePressure int
	if input.VMVfsCachePressure != nil {
		vmVfsCachePressure = int(*input.VMVfsCachePressure)
	}
	return []any{
		map[string]any{
			"fs_aio_max_nr":                      fsAioMaxNr,
			"fs_file_max":                        fsFileMax,
			"fs_inotify_max_user_watches":        fsInotifyMaxUserWatches,
			"fs_nr_open":                         fsNrOpen,
			"kernel_threads_max":                 kernelThreadsMax,
			"net_core_netdev_max_backlog":        netCoreNetdevMaxBacklog,
			"net_core_optmem_max":                netCoreOptmemMax,
			"net_core_rmem_default":              netCoreRmemDefault,
			"net_core_rmem_max":                  netCoreRmemMax,
			"net_core_somaxconn":                 netCoreSomaxconn,
			"net_core_wmem_default":              netCoreWmemDefault,
			"net_core_wmem_max":                  netCoreWmemMax,
			"net_ipv4_ip_local_port_range_min":   netIpv4IpLocalPortRangeMin,
			"net_ipv4_ip_local_port_range_max":   netIpv4IpLocalPortRangeMax,
			"net_ipv4_neigh_default_gc_thresh1":  netIpv4NeighDefaultGcThresh1,
			"net_ipv4_neigh_default_gc_thresh2":  netIpv4NeighDefaultGcThresh2,
			"net_ipv4_neigh_default_gc_thresh3":  netIpv4NeighDefaultGcThresh3,
			"net_ipv4_tcp_fin_timeout":           netIpv4TcpFinTimeout,
			"net_ipv4_tcp_keepalive_intvl":       netIpv4TcpkeepaliveIntvl,
			"net_ipv4_tcp_keepalive_probes":      netIpv4TcpKeepaliveProbes,
			"net_ipv4_tcp_keepalive_time":        netIpv4TcpKeepaliveTime,
			"net_ipv4_tcp_max_syn_backlog":       netIpv4TcpMaxSynBacklog,
			"net_ipv4_tcp_max_tw_buckets":        netIpv4TcpMaxTwBuckets,
			"net_ipv4_tcp_tw_reuse":              netIpv4TcpTwReuse,
			"net_netfilter_nf_conntrack_buckets": netNetfilterNfConntrackBuckets,
			"net_netfilter_nf_conntrack_max":     netNetfilterNfConntrackMax,
			"vm_max_map_count":                   vmMaxMapCount,
			"vm_swappiness":                      vmSwappiness,
			"vm_vfs_cache_pressure":              vmVfsCachePressure,
		},
	}, nil
}

func FindDefaultNodePool(input *[]managedclusters.ManagedClusterAgentPoolProfile, d *pluginsdk.ResourceData) (*managedclusters.ManagedClusterAgentPoolProfile, error) {
	// first try loading this from the Resource Data if possible (e.g. when Created)
	defaultNodePoolName := d.Get("default_node_pool.0.name")
	tempNodePoolName := d.Get("default_node_pool.0.temporary_name_for_rotation")

	var agentPool *managedclusters.ManagedClusterAgentPoolProfile
	if defaultNodePoolName != "" {
		// find it
		for _, v := range *input {
			if v.Name == defaultNodePoolName {
				agentPool = &v
				break
			}
		}
	}

	// fallback to the temp node pool or other system node pools that exist for the cluster
	if agentPool == nil {
		// otherwise we need to fall back to the name of the first agent pool
		for _, v := range *input {
			if v.Name == "" {
				continue
			}
			if *v.Mode != managedclusters.AgentPoolModeSystem {
				continue
			}

			if v.Name == tempNodePoolName {
				defaultNodePoolName = v.Name
				agentPool = &v
				break
			}

			defaultNodePoolName = v.Name
			agentPool = &v
			break
		}

		if defaultNodePoolName == nil {
			return nil, errors.New("unable to Determine Default Agent Pool")
		}
	}

	if agentPool == nil {
		return nil, fmt.Errorf("the Default Agent Pool %q was not found", defaultNodePoolName)
	}

	return agentPool, nil
}

func ExpandClusterNodePoolUpgradeSettings(input []any) *managedclusters.AgentPoolUpgradeSettings {
	setting := &managedclusters.AgentPoolUpgradeSettings{}
	if len(input) == 0 || input[0] == nil {
		return nil
	}

	v := input[0].(map[string]any)
	if maxSurgeRaw := v["max_surge"].(string); maxSurgeRaw != "" {
		setting.MaxSurge = pointer.To(maxSurgeRaw)
	}

	if drainTimeoutInMinutesRaw, ok := v["drain_timeout_in_minutes"].(int); ok {
		setting.DrainTimeoutInMinutes = pointer.To(int64(drainTimeoutInMinutesRaw))
	}
	if nodeSoakDurationInMinutesRaw, ok := v["node_soak_duration_in_minutes"].(int); ok {
		setting.NodeSoakDurationInMinutes = pointer.To(int64(nodeSoakDurationInMinutesRaw))
	}
	if undrainableNodeBehaviorRaw, ok := v["undrainable_node_behavior"].(string); ok && undrainableNodeBehaviorRaw != "" {
		setting.UndrainableNodeBehavior = pointer.ToEnum[managedclusters.UndrainableNodeBehavior](undrainableNodeBehaviorRaw)
	}

	return setting
}

func ExpandClusterPoolNetworkProfile(input []any) *managedclusters.AgentPoolNetworkProfile {
	if len(input) == 0 || input[0] == nil {
		return nil
	}
	v := input[0].(map[string]any)
	return &managedclusters.AgentPoolNetworkProfile{
		AllowedHostPorts:          ExpandClusterPoolNetworkProfileAllowedHostPorts(v["allowed_host_ports"].([]any)),
		ApplicationSecurityGroups: pluginsdk.ExpandStringSlice(v["application_security_group_ids"].([]any)),
		NodePublicIPTags:          ExpandClusterPoolNetworkProfileNodePublicIPTags(v["node_public_ip_tags"].(map[string]any)),
	}
}

func ExpandClusterPoolNetworkProfileAllowedHostPorts(input []any) *[]managedclusters.PortRange {
	if len(input) == 0 {
		return nil
	}
	out := make([]managedclusters.PortRange, 0)
	for _, v := range input {
		raw := v.(map[string]any)
		var portEnd, portStart int64
		var protocol managedclusters.Protocol
		if raw["port_end"] != nil {
			portEnd = int64(raw["port_end"].(int))
		}
		if raw["port_start"] != nil {
			portStart = int64(raw["port_start"].(int))
		}
		if raw["protocol"] != nil {
			protocol = managedclusters.Protocol(raw["protocol"].(string))
		}
		out = append(out, managedclusters.PortRange{
			PortEnd:   pointer.To(portEnd),
			PortStart: pointer.To(portStart),
			Protocol:  pointer.To(protocol),
		})
	}
	return &out
}

func ExpandClusterPoolNetworkProfileNodePublicIPTags(input map[string]any) *[]managedclusters.IPTag {
	if len(input) == 0 {
		return nil
	}
	out := make([]managedclusters.IPTag, 0)

	for key, val := range input {
		ipTag := managedclusters.IPTag{
			IPTagType: pointer.To(key),
			Tag:       pointer.To(val.(string)),
		}
		out = append(out, ipTag)
	}
	return &out
}

func expandManagedClusterAgentPoolSecurityProfile(input []any) *managedclusters.AgentPoolSecurityProfile {
	if len(input) == 0 || input[0] == nil {
		return &managedclusters.AgentPoolSecurityProfile{
			EnableSecureBoot: pointer.To(false),
			EnableVTPM:       pointer.To(false),
		}
	}

	v := input[0].(map[string]any)
	return &managedclusters.AgentPoolSecurityProfile{
		EnableSecureBoot: pointer.To(v["secure_boot_enabled"].(bool)),
		EnableVTPM:       pointer.To(v["vtpm_enabled"].(bool)),
	}
}

func flattenManagedClusterAgentPoolSecurityProfile(input *managedclusters.AgentPoolSecurityProfile) []any {
	if input == nil {
		return []any{}
	}

	return []any{
		map[string]any{
			"secure_boot_enabled": pointer.From(input.EnableSecureBoot),
			"vtpm_enabled":        pointer.From(input.EnableVTPM),
		},
	}
}

func FlattenClusterPoolNetworkProfile(input *managedclusters.AgentPoolNetworkProfile) []any {
	if input == nil || input.NodePublicIPTags == nil && input.AllowedHostPorts == nil && input.ApplicationSecurityGroups == nil {
		return []any{}
	}
	return []any{
		map[string]any{
			"allowed_host_ports":             FlattenClusterPoolNetworkProfileAllowedHostPorts(input.AllowedHostPorts),
			"application_security_group_ids": pluginsdk.FlattenSlice(input.ApplicationSecurityGroups),
			"node_public_ip_tags":            FlattenClusterPoolNetworkProfileNodePublicIPTags(input.NodePublicIPTags),
		},
	}
}

func FlattenClusterPoolNetworkProfileAllowedHostPorts(input *[]managedclusters.PortRange) []any {
	if input == nil {
		return []any{}
	}
	out := make([]any, 0)
	for _, portRange := range *input {
		out = append(out, map[string]any{
			"port_end":   pointer.From(portRange.PortEnd),
			"port_start": pointer.From(portRange.PortStart),
			"protocol":   pointer.From(portRange.Protocol),
		})
	}
	return out
}

func FlattenClusterPoolNetworkProfileNodePublicIPTags(input *[]managedclusters.IPTag) map[string]any {
	if input == nil {
		return map[string]any{}
	}
	out := make(map[string]any)

	for _, tag := range *input {
		if tag.IPTagType != nil {
			out[*tag.IPTagType] = tag.Tag
		}
	}

	return out
}

func ValidateLocalDNSProfileOverrides(prefix string) pluginsdk.CustomizeDiffFunc {
	return func(ctx context.Context, d *pluginsdk.ResourceDiff, meta any) error {
		if _, ok := d.GetOk(prefix + "local_dns"); !ok {
			return nil
		}

		if v, ok := d.GetOk(prefix + "local_dns.0.virtual_network_dns_override"); ok {
			seenDomains := make(map[string]struct{})
			for _, item := range v.(*pluginsdk.Set).List() {
				override := item.(map[string]any)
				domain := override["domain"].(string)
				if _, exists := seenDomains[domain]; exists {
					return fmt.Errorf("under `virtual_network_dns_override`, duplicate `domain` %q is not allowed", domain)
				}
				seenDomains[domain] = struct{}{}

				forwardDest := override["forward_destination"].(string)
				protocol := override["protocol"].(string)
				serveStale := override["serve_stale"].(string)

				if domain == "." && strings.EqualFold(forwardDest, string(agentpools.LocalDNSForwardDestinationClusterCoreDNS)) {
					return errors.New("under `virtual_network_dns_override`, the `forward_destination` for the root zone ('.') cannot be 'ClusterCoreDNS'")
				}

				if domain == "cluster.local" && strings.EqualFold(forwardDest, string(agentpools.LocalDNSForwardDestinationVnetDNS)) {
					return errors.New("under `virtual_network_dns_override`, the `forward_destination` for 'cluster.local' cannot be 'VnetDNS'")
				}

				if strings.EqualFold(protocol, string(agentpools.LocalDNSProtocolForceTCP)) && strings.EqualFold(serveStale, string(agentpools.LocalDNSServeStaleVerify)) {
					return fmt.Errorf("under `virtual_network_dns_override` for domain %q, when `protocol` is 'ForceTCP', `serve_stale` cannot be 'Verify'. Use 'Immediate' instead", domain)
				}
			}
		}

		if v, ok := d.GetOk(prefix + "local_dns.0.kube_dns_override"); ok {
			seenDomains := make(map[string]struct{})
			for _, item := range v.(*pluginsdk.Set).List() {
				override := item.(map[string]any)
				domain := override["domain"].(string)
				if _, exists := seenDomains[domain]; exists {
					return fmt.Errorf("under `kube_dns_override`, duplicate `domain` %q is not allowed", domain)
				}
				seenDomains[domain] = struct{}{}

				forwardDest := override["forward_destination"].(string)
				protocol := override["protocol"].(string)
				serveStale := override["serve_stale"].(string)

				if domain == "cluster.local" && strings.EqualFold(forwardDest, string(agentpools.LocalDNSForwardDestinationVnetDNS)) {
					return errors.New("under `kube_dns_override`, the `forward_destination` for 'cluster.local' cannot be 'VnetDNS'")
				}

				if strings.EqualFold(protocol, string(agentpools.LocalDNSProtocolForceTCP)) && strings.EqualFold(serveStale, string(agentpools.LocalDNSServeStaleVerify)) {
					return fmt.Errorf("under `kube_dns_override` for domain %q, when `protocol` is 'ForceTCP', `serve_stale` cannot be 'Verify'. Use 'Immediate' instead", domain)
				}
			}
		}

		return nil
	}
}
