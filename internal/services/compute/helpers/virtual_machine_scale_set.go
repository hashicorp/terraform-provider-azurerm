// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2022-03-03/galleryapplicationversions"
	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2025-04-01/virtualmachinescalesets"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/applicationsecuritygroups"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/networksecuritygroups"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/publicipprefixes"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func VirtualMachineScaleSetAdditionalCapabilitiesSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				// NOTE: requires registration to use:
				// $ az feature show --namespace Microsoft.Compute --name UltraSSDWithVMSS
				// $ az provider register -n Microsoft.Compute
				"ultra_ssd_enabled": {
					Description: "Whether the capacity to enable Data Disks of the `UltraSSD_LRS` Storage Account type should be supported on this Virtual Machine Scale Set.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					ForceNew:    true,
					Default:     false,
				},
			},
		},
	}
}

func ExpandVirtualMachineScaleSetAdditionalCapabilities(input []any) *virtualmachinescalesets.AdditionalCapabilities {
	capabilities := virtualmachinescalesets.AdditionalCapabilities{}

	if len(input) > 0 {
		raw := input[0].(map[string]any)

		capabilities.UltraSSDEnabled = pointer.To(raw["ultra_ssd_enabled"].(bool))
	}

	return &capabilities
}

func FlattenVirtualMachineScaleSetAdditionalCapabilities(input *virtualmachinescalesets.AdditionalCapabilities) []any {
	if input == nil {
		return []any{}
	}

	return []any{
		map[string]any{
			"ultra_ssd_enabled": pointer.From(input.UltraSSDEnabled),
		},
	}
}

func VirtualMachineScaleSetNetworkInterfaceSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Required: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The Name which should be used for this Network Interface.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ForceNew:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},
				"ip_configuration": VirtualMachineScaleSetIPConfigurationSchema(),

				"auxiliary_mode": {
					Description: "The auxiliary mode used to enable network high-performance feature on Network Virtual Appliances (NVAs). This feature offers competitive performance in Connections Per Second (CPS) optimization, along with improvements to handling large amounts of simultaneous connections.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					ValidateFunc: validation.StringInSlice([]string{
						// None is not exposed
						string(virtualmachinescalesets.NetworkInterfaceAuxiliaryModeAcceleratedConnections),
						string(virtualmachinescalesets.NetworkInterfaceAuxiliaryModeFloating),
					}, false),
				},

				"auxiliary_sku": {
					Description: "The SKU used for the network high-performance feature on Network Virtual Appliances (NVAs).",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					ValidateFunc: validation.StringInSlice([]string{
						// None is not exposed
						string(virtualmachinescalesets.NetworkInterfaceAuxiliarySkuAEight),
						string(virtualmachinescalesets.NetworkInterfaceAuxiliarySkuAFour),
						string(virtualmachinescalesets.NetworkInterfaceAuxiliarySkuAOne),
						string(virtualmachinescalesets.NetworkInterfaceAuxiliarySkuATwo),
					}, false),
				},

				"dns_servers": {
					Description: "A list of IP Addresses of DNS Servers which should be assigned to the Network Interface.",
					Type:        pluginsdk.TypeList,
					Optional:    true,
					Elem: &pluginsdk.Schema{
						Type:         pluginsdk.TypeString,
						ValidateFunc: validation.StringIsNotEmpty,
					},
				},
				"accelerated_networking_enabled": {
					Description: "Whether this Network Interface supports Accelerated Networking.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},
				"ip_forwarding_enabled": {
					Description: "Whether this Network Interface supports IP Forwarding.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},
				"network_security_group_id": {
					Description:  "The ID of a Network Security Group which should be assigned to this Network Interface.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: networksecuritygroups.ValidateNetworkSecurityGroupID,
				},
				"primary": {
					Description: "Whether this is the Primary IP Configuration.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},
			},
		},
	}
}

func VirtualMachineScaleSetGalleryApplicationSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 100,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"version_id": {
					Description:  "The Gallery Application Version resource ID.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ForceNew:     true,
					ValidateFunc: galleryapplicationversions.ValidateApplicationVersionID,
				},

				// Example: https://mystorageaccount.blob.core.windows.net/configurations/settings.config
				"configuration_blob_uri": {
					Description:  "The URI to an Azure Blob that will replace the default configuration for the package if provided.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ForceNew:     true,
					ValidateFunc: validation.IsURLWithHTTPorHTTPS,
				},

				"order": {
					Description:  "The order in which the packages have to be installed.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ForceNew:     true,
					Default:      0,
					ValidateFunc: validation.IntBetween(0, math.MaxInt32),
				},

				// NOTE: Per the service team, "this is a pass through value that we just add to the model but don't depend on. It can be any string."
				"tag": {
					Description:  "A passthrough value for more generic context. This field can be any valid `string` value.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ForceNew:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},
			},
		},
	}
}

func ExpandVirtualMachineScaleSetGalleryApplication(input []any) *[]virtualmachinescalesets.VMGalleryApplication {
	if len(input) == 0 {
		return nil
	}

	out := make([]virtualmachinescalesets.VMGalleryApplication, 0)

	for _, v := range input {
		packageReferenceId := v.(map[string]any)["version_id"].(string)
		configurationReference := v.(map[string]any)["configuration_blob_uri"].(string)
		order := v.(map[string]any)["order"].(int)
		tag := v.(map[string]any)["tag"].(string)

		app := &virtualmachinescalesets.VMGalleryApplication{
			PackageReferenceId:     packageReferenceId,
			ConfigurationReference: pointer.To(configurationReference),
			Order:                  pointer.To(int64(order)),
			Tags:                   pointer.To(tag),
		}

		out = append(out, *app)
	}

	return &out
}

func FlattenVirtualMachineScaleSetGalleryApplication(input *[]virtualmachinescalesets.VMGalleryApplication) []any {
	if len(*input) == 0 {
		return []any{}
	}

	out := make([]any, 0)

	for _, v := range *input {
		var configurationReference, tag string
		var order int

		if v.ConfigurationReference != nil {
			configurationReference = *v.ConfigurationReference
		}

		if v.Order != nil {
			order = int(*v.Order)
		}

		if v.Tags != nil {
			tag = *v.Tags
		}

		app := map[string]any{
			"version_id":             v.PackageReferenceId,
			"configuration_blob_uri": configurationReference,
			"order":                  order,
			"tag":                    tag,
		}

		out = append(out, app)
	}

	return out
}

func VirtualMachineScaleSetScaleInPolicySchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"rule": {
					Description:  "The scale-in policy rule that decides which Virtual Machines are chosen for removal when a Virtual Machine Scale Set is scaled in. For more information about scale in policy, [refer to this doc](https://learn.microsoft.com/azure/virtual-machine-scale-sets/virtual-machine-scale-sets-scale-in-policy).",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Default:      string(virtualmachinescalesets.VirtualMachineScaleSetScaleInRulesDefault),
					ValidateFunc: validation.StringInSlice(virtualmachinescalesets.PossibleValuesForVirtualMachineScaleSetScaleInRules(), false),
				},

				"force_deletion_enabled": {
					Description: "Whether the Virtual Machines chosen for removal should be force deleted when the Virtual Machine Scale Set is being scaled-in.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},
			},
		},
	}
}

func ExpandVirtualMachineScaleSetScaleInPolicy(input []any) *virtualmachinescalesets.ScaleInPolicy {
	if len(input) == 0 {
		return nil
	}

	rule := input[0].(map[string]any)["rule"].(string)
	forceDeletion := input[0].(map[string]any)["force_deletion_enabled"].(bool)

	return &virtualmachinescalesets.ScaleInPolicy{
		Rules:         &[]virtualmachinescalesets.VirtualMachineScaleSetScaleInRules{virtualmachinescalesets.VirtualMachineScaleSetScaleInRules(rule)},
		ForceDeletion: pointer.To(forceDeletion),
	}
}

func FlattenVirtualMachineScaleSetScaleInPolicy(input *virtualmachinescalesets.ScaleInPolicy) []any {
	if input == nil {
		return []any{}
	}

	rule := string(virtualmachinescalesets.VirtualMachineScaleSetScaleInRulesDefault)
	var forceDeletion bool
	if rules := input.Rules; rules != nil && len(*rules) > 0 {
		rule = string((*rules)[0])
	}

	if input.ForceDeletion != nil {
		forceDeletion = *input.ForceDeletion
	}

	return []any{
		map[string]any{
			"rule":                   rule,
			"force_deletion_enabled": forceDeletion,
		},
	}
}

func VirtualMachineScaleSetSpotRestorePolicySchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		Computed: true, // azignore:AZS007 - pre-existing violation
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"enabled": {
					Description: "Whether the Spot-Try-Restore feature should be enabled. The Spot-Try-Restore feature will attempt to automatically restore the evicted Spot Virtual Machine Scale Set VM instances opportunistically based on capacity availability and pricing constraints.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					ForceNew:    true,
					Default:     false,
				},

				"timeout": {
					Description:  "The length of time that the Virtual Machine Scale Set should attempt to restore the Spot VM instances which have been evicted. The time duration should be between `15` minutes and `120` minutes (inclusive). The time duration should be specified in the ISO 8601 format.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ForceNew:     true,
					Default:      "PT1H",
					ValidateFunc: validation.ISO8601DurationBetween("PT15M", "PT2H"),
				},
			},
		},
	}
}

func ExpandVirtualMachineScaleSetSpotRestorePolicy(input []any) *virtualmachinescalesets.SpotRestorePolicy {
	if len(input) == 0 {
		return nil
	}

	enabled := input[0].(map[string]any)["enabled"].(bool)
	timeout := input[0].(map[string]any)["timeout"].(string)

	return &virtualmachinescalesets.SpotRestorePolicy{
		Enabled:        pointer.To(enabled),
		RestoreTimeout: pointer.To(timeout),
	}
}

func FlattenVirtualMachineScaleSetSpotRestorePolicy(input *virtualmachinescalesets.SpotRestorePolicy) []any {
	if input == nil {
		return []any{}
	}

	return []any{
		map[string]any{
			"enabled": pointer.From(input.Enabled),
			"timeout": pointer.From(input.RestoreTimeout),
		},
	}
}

func ExpandVirtualMachineScaleSetResiliency(automaticZoneRebalancingEnabled, resilientVMCreationEnabled, resilientVMDeletionEnabled bool) *virtualmachinescalesets.ResiliencyPolicy {
	result := &virtualmachinescalesets.ResiliencyPolicy{}

	result.AutomaticZoneRebalancingPolicy = &virtualmachinescalesets.AutomaticZoneRebalancingPolicy{
		Enabled:           pointer.To(automaticZoneRebalancingEnabled),
		RebalanceBehavior: pointer.To(virtualmachinescalesets.RebalanceBehaviorCreateBeforeDelete),
		RebalanceStrategy: pointer.To(virtualmachinescalesets.RebalanceStrategyRecreate),
	}

	result.ResilientVMCreationPolicy = &virtualmachinescalesets.ResilientVMCreationPolicy{
		Enabled: pointer.To(resilientVMCreationEnabled),
	}

	result.ResilientVMDeletionPolicy = &virtualmachinescalesets.ResilientVMDeletionPolicy{
		Enabled: pointer.To(resilientVMDeletionEnabled),
	}

	return result
}

func FlattenVirtualMachineScaleSetResiliency(input *virtualmachinescalesets.ResiliencyPolicy) (automaticZoneRebalancingEnabled, resilientVMCreationEnabled, resilientVMDeletionEnabled bool) {
	if input == nil {
		return automaticZoneRebalancingEnabled, resilientVMCreationEnabled, resilientVMDeletionEnabled
	}

	if automaticZoneRebalancing := input.AutomaticZoneRebalancingPolicy; automaticZoneRebalancing != nil {
		automaticZoneRebalancingEnabled = pointer.From(automaticZoneRebalancing.Enabled)
	}

	if vmCreation := input.ResilientVMCreationPolicy; vmCreation != nil {
		resilientVMCreationEnabled = pointer.From(vmCreation.Enabled)
	}

	if vmDeletion := input.ResilientVMDeletionPolicy; vmDeletion != nil {
		resilientVMDeletionEnabled = pointer.From(vmDeletion.Enabled)
	}

	return
}

func OrchestratedVirtualMachineScaleSetAutomaticZoneRebalancingCustomizeDiff(ctx context.Context, diff *pluginsdk.ResourceDiff, v any) error {
	if !diff.Get("automatic_zone_rebalancing_enabled").(bool) {
		return nil
	}

	if _, ok := diff.GetOk("zones"); !ok {
		return errors.New("`zones` must be specified when `automatic_zone_rebalancing_enabled` is set to `true`")
	}

	if extensions, ok := diff.GetOk("extension"); ok {
		for _, ext := range extensions.(*pluginsdk.Set).List() {
			extType := ext.(map[string]any)["type"].(string)
			if extType == "ApplicationHealthLinux" || extType == "ApplicationHealthWindows" {
				return nil
			}
		}
	}

	return errors.New("`automatic_zone_rebalancing_enabled` can only be set to `true` when a health extension is configured")
}

func VirtualMachineScaleSetAutomaticZoneRebalancingCustomizeDiff(ctx context.Context, diff *pluginsdk.ResourceDiff, v any) error {
	if !diff.Get("automatic_zone_rebalancing_enabled").(bool) {
		return nil
	}

	if _, ok := diff.GetOk("zones"); !ok {
		return errors.New("`zones` must be specified when `automatic_zone_rebalancing_enabled` is set to `true`")
	}

	if extensions, ok := diff.GetOk("extension"); ok {
		for _, ext := range extensions.(*pluginsdk.Set).List() {
			extType := ext.(map[string]any)["type"].(string)
			if extType == "ApplicationHealthLinux" || extType == "ApplicationHealthWindows" {
				return nil
			}
		}
	}

	if healthProbeID := diff.GetRawConfig().GetAttr("health_probe_id"); !healthProbeID.IsNull() {
		return nil
	}

	return errors.New("`automatic_zone_rebalancing_enabled` can only be set to `true` when a `health_probe_id` or a health extension is configured")
}

func VirtualMachineScaleSetNetworkInterfaceSchemaForDataSource() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Computed: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of the network interface configuration.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"ip_configuration": VirtualMachineScaleSetIPConfigurationSchemaForDataSource(),

				"auxiliary_mode": {
					Description: "The auxiliary mode for the network interface.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"auxiliary_sku": {
					Description: "The auxiliary SKU for the network interface.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"dns_servers": {
					Description: "An array of the DNS servers in use.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},
				"accelerated_networking_enabled": {
					Description: "Whether accelerated networking is enabled.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},
				"ip_forwarding_enabled": {
					Description: "Whether IP forwarding is enabled on this NIC.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},
				"network_security_group_id": {
					Description: "The identifier for the Network Security Group.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
				"primary": {
					Description: "Whether network interfaces created from the network interface configuration will be the primary NIC of the VM.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},
			},
		},
	}
}

func VirtualMachineScaleSetIPConfigurationSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Required: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The Name which should be used for this IP Configuration.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				// Optional
				"application_gateway_backend_address_pool_ids": {
					Description: "A list of Backend Address Pools ID's from an Application Gateway which this Virtual Machine Scale Set should be connected to.",
					Type:        pluginsdk.TypeSet,
					Optional:    true,
					Set:         pluginsdk.HashString,
					Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
				},

				"application_security_group_ids": {
					Description: "A list of Application Security Group ID's which this Virtual Machine Scale Set should be connected to.",
					Type:        pluginsdk.TypeSet,
					Optional:    true,
					MaxItems:    20,
					Set:         pluginsdk.HashString,
					Elem: &pluginsdk.Schema{
						Type:         pluginsdk.TypeString,
						ValidateFunc: applicationsecuritygroups.ValidateApplicationSecurityGroupID,
					},
				},

				"load_balancer_backend_address_pool_ids": {
					Description: "A list of Backend Address Pools ID's from a Load Balancer which this Virtual Machine Scale Set should be connected to.",
					Type:        pluginsdk.TypeSet,
					Optional:    true,
					Set:         pluginsdk.HashString,
					Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
				},

				"load_balancer_inbound_nat_rules_ids": {
					Description: "A list of NAT Rule ID's from a Load Balancer which this Virtual Machine Scale Set should be connected to.",
					Type:        pluginsdk.TypeSet,
					Optional:    true,
					Set:         pluginsdk.HashString,
					Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
				},

				"primary": {
					Description: "Whether this is the Primary IP Configuration for this Network Interface.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},

				"public_ip_address": VirtualMachineScaleSetPublicIPAddressSchema(),

				"subnet_id": {
					Description:  "The ID of the Subnet which this IP Configuration should be connected to.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: commonids.ValidateSubnetID,
				},

				"version": {
					Description:  "The Internet Protocol Version which should be used for this IP Configuration.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Default:      string(virtualmachinescalesets.IPVersionIPvFour),
					ValidateFunc: validation.StringInSlice(virtualmachinescalesets.PossibleValuesForIPVersion(), false),
				},
			},
		},
	}
}

func VirtualMachineScaleSetIPConfigurationSchemaForDataSource() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Computed: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of the IP configuration.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"application_gateway_backend_address_pool_ids": {
					Description: "An array of references to backend address pools of Application Gateways.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"application_security_group_ids": {
					Description: "The Application Security Group IDs to use.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"load_balancer_backend_address_pool_ids": {
					Description: "An array of references to backend address pools of load balancers.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"load_balancer_inbound_nat_rules_ids": {
					Description: "An array of references to inbound NAT pools for load balancers.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"primary": {
					Description: "If this ip_configuration is the primary one.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"public_ip_address": VirtualMachineScaleSetPublicIPAddressSchemaForDataSource(),

				"subnet_id": {
					Description: "The identifier of the subnet.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"version": {
					Type:     pluginsdk.TypeString,
					Computed: true,
				},
			},
		},
	}
}

func VirtualMachineScaleSetPublicIPAddressSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The Name of the Public IP Address Configuration.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"domain_name_label": {
					Description:  "The Prefix which should be used for the Domain Name Label for each Virtual Machine Instance. Azure concatenates the Domain Name Label and Virtual Machine Index to create a unique Domain Name Label for each Virtual Machine.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},
				"idle_timeout_in_minutes": {
					Description:  "The Idle Timeout in Minutes for the Public IP Address.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					Computed:     true, // azignore:AZS007 - pre-existing violation
					ValidateFunc: validation.IntBetween(4, 32),
				},
				"ip_tag": {
					// TODO: does this want to be a Set?
					Type:     pluginsdk.TypeList,
					Optional: true,
					ForceNew: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"tag": {
								Description:  "The IP Tag associated with the Public IP, such as `SQL` or `Storage`.",
								Type:         pluginsdk.TypeString,
								Required:     true,
								ForceNew:     true,
								ValidateFunc: validation.StringIsNotEmpty,
							},
							"type": {
								Description:  "The Type of IP Tag, such as `FirstPartyUsage`.",
								Type:         pluginsdk.TypeString,
								Required:     true,
								ForceNew:     true,
								ValidateFunc: validation.StringIsNotEmpty,
							},
						},
					},
				},
				"version": {
					Description:  "The Internet Protocol Version which should be used for this public IP address.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ForceNew:     true,
					Default:      string(virtualmachinescalesets.IPVersionIPvFour),
					ValidateFunc: validation.StringInSlice(virtualmachinescalesets.PossibleValuesForIPVersion(), false),
				},
				// TODO: preview feature
				// $ az feature register --namespace Microsoft.Network --name AllowBringYourOwnPublicIpAddress
				// $ az provider register -n Microsoft.Network
				"public_ip_prefix_id": {
					Description:  "The ID of the Public IP Address Prefix from where Public IP Addresses should be allocated.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ForceNew:     true,
					ValidateFunc: publicipprefixes.ValidatePublicIPPrefixID,
				},
			},
		},
	}
}

func VirtualMachineScaleSetPublicIPAddressSchemaForDataSource() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Description: "The Virtual Machines scale set IP Configuration's PublicIPAddress configuration.",
		Type:        pluginsdk.TypeList,
		Computed:    true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of the public IP address configuration.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"domain_name_label": {
					Description: "The domain name label for the DNS settings.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"idle_timeout_in_minutes": {
					Description: "The idle timeout in minutes.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"ip_tag": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"tag": {
								Description: "The IP Tag associated with the Public IP.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"type": {
								Description: "The Type of IP Tag.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"public_ip_prefix_id": {
					Description: "The ID of the public IP prefix.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"version": {
					Description: "The Internet Protocol Version of the public IP address.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
			},
		},
	}
}

func ExpandVirtualMachineScaleSetNetworkInterface(input []any) (*[]virtualmachinescalesets.VirtualMachineScaleSetNetworkConfiguration, error) {
	output := make([]virtualmachinescalesets.VirtualMachineScaleSetNetworkConfiguration, 0)

	for _, v := range input {
		raw := v.(map[string]any)

		dnsServers := pluginsdk.ExpandStringSlice(raw["dns_servers"].([]any))

		ipConfigurations := make([]virtualmachinescalesets.VirtualMachineScaleSetIPConfiguration, 0)
		ipConfigurationsRaw := raw["ip_configuration"].([]any)
		for _, configV := range ipConfigurationsRaw {
			configRaw := configV.(map[string]any)
			ipConfiguration, err := ExpandVirtualMachineScaleSetIPConfiguration(configRaw)
			if err != nil {
				return nil, err
			}

			ipConfigurations = append(ipConfigurations, *ipConfiguration)
		}

		config := virtualmachinescalesets.VirtualMachineScaleSetNetworkConfiguration{
			Name: raw["name"].(string),
			Properties: &virtualmachinescalesets.VirtualMachineScaleSetNetworkConfigurationProperties{
				DnsSettings: &virtualmachinescalesets.VirtualMachineScaleSetNetworkConfigurationDnsSettings{
					DnsServers: dnsServers,
				},
				EnableAcceleratedNetworking: pointer.To(raw["accelerated_networking_enabled"].(bool)),
				EnableIPForwarding:          pointer.To(raw["ip_forwarding_enabled"].(bool)),
				IPConfigurations:            ipConfigurations,
				Primary:                     pointer.To(raw["primary"].(bool)),
			},
		}

		if auxiliaryMode := raw["auxiliary_mode"].(string); auxiliaryMode != "" {
			config.Properties.AuxiliaryMode = pointer.ToEnum[virtualmachinescalesets.NetworkInterfaceAuxiliaryMode](auxiliaryMode)
		}

		if auxiliarySku := raw["auxiliary_sku"].(string); auxiliarySku != "" {
			config.Properties.AuxiliarySku = pointer.ToEnum[virtualmachinescalesets.NetworkInterfaceAuxiliarySku](auxiliarySku)
		}

		if nsgId := raw["network_security_group_id"].(string); nsgId != "" {
			config.Properties.NetworkSecurityGroup = &virtualmachinescalesets.SubResource{
				Id: pointer.To(nsgId),
			}
		}

		output = append(output, config)
	}

	return &output, nil
}

func ExpandVirtualMachineScaleSetIPConfiguration(raw map[string]any) (*virtualmachinescalesets.VirtualMachineScaleSetIPConfiguration, error) {
	applicationGatewayBackendAddressPoolIdsRaw := raw["application_gateway_backend_address_pool_ids"].(*pluginsdk.Set).List()
	applicationGatewayBackendAddressPoolIds := ExpandIDsToSubResources(applicationGatewayBackendAddressPoolIdsRaw)

	applicationSecurityGroupIdsRaw := raw["application_security_group_ids"].(*pluginsdk.Set).List()
	applicationSecurityGroupIds := ExpandIDsToSubResources(applicationSecurityGroupIdsRaw)

	loadBalancerBackendAddressPoolIdsRaw := raw["load_balancer_backend_address_pool_ids"].(*pluginsdk.Set).List()
	loadBalancerBackendAddressPoolIds := ExpandIDsToSubResources(loadBalancerBackendAddressPoolIdsRaw)

	loadBalancerInboundNatPoolIdsRaw := raw["load_balancer_inbound_nat_rules_ids"].(*pluginsdk.Set).List()
	loadBalancerInboundNatPoolIds := ExpandIDsToSubResources(loadBalancerInboundNatPoolIdsRaw)

	primary := raw["primary"].(bool)
	version := virtualmachinescalesets.IPVersion(raw["version"].(string))
	if primary && version == virtualmachinescalesets.IPVersionIPvSix {
		return nil, errors.New("an IPv6 Primary IP Configuration is unsupported - instead add a IPv4 IP Configuration as the Primary and make the IPv6 IP Configuration the secondary")
	}

	ipConfiguration := virtualmachinescalesets.VirtualMachineScaleSetIPConfiguration{
		Name: raw["name"].(string),
		Properties: &virtualmachinescalesets.VirtualMachineScaleSetIPConfigurationProperties{
			Primary:                               pointer.To(primary),
			PrivateIPAddressVersion:               pointer.To(version),
			ApplicationGatewayBackendAddressPools: applicationGatewayBackendAddressPoolIds,
			ApplicationSecurityGroups:             applicationSecurityGroupIds,
			LoadBalancerBackendAddressPools:       loadBalancerBackendAddressPoolIds,
			LoadBalancerInboundNatPools:           loadBalancerInboundNatPoolIds,
		},
	}

	if subnetId := raw["subnet_id"].(string); subnetId != "" {
		ipConfiguration.Properties.Subnet = &virtualmachinescalesets.ApiEntityReference{
			Id: pointer.To(subnetId),
		}
	}

	publicIPConfigsRaw := raw["public_ip_address"].([]any)
	if len(publicIPConfigsRaw) > 0 {
		publicIPConfigRaw := publicIPConfigsRaw[0].(map[string]any)
		ipConfiguration.Properties.PublicIPAddressConfiguration = ExpandVirtualMachineScaleSetPublicIPAddress(publicIPConfigRaw)
	}

	return &ipConfiguration, nil
}

func ExpandVirtualMachineScaleSetPublicIPAddress(raw map[string]any) *virtualmachinescalesets.VirtualMachineScaleSetPublicIPAddressConfiguration {
	ipTagsRaw := raw["ip_tag"].([]any)
	ipTags := make([]virtualmachinescalesets.VirtualMachineScaleSetIPTag, 0)
	for _, ipTagV := range ipTagsRaw {
		ipTagRaw := ipTagV.(map[string]any)
		ipTags = append(ipTags, virtualmachinescalesets.VirtualMachineScaleSetIPTag{
			Tag:       pointer.To(ipTagRaw["tag"].(string)),
			IPTagType: pointer.To(ipTagRaw["type"].(string)),
		})
	}

	publicIPAddressConfig := virtualmachinescalesets.VirtualMachineScaleSetPublicIPAddressConfiguration{
		Name: raw["name"].(string),
		Properties: &virtualmachinescalesets.VirtualMachineScaleSetPublicIPAddressConfigurationProperties{
			IPTags:                 &ipTags,
			PublicIPAddressVersion: pointer.ToEnum[virtualmachinescalesets.IPVersion](raw["version"].(string)),
		},
	}

	if domainNameLabel := raw["domain_name_label"].(string); domainNameLabel != "" {
		publicIPAddressConfig.Properties.DnsSettings = &virtualmachinescalesets.VirtualMachineScaleSetPublicIPAddressConfigurationDnsSettings{
			DomainNameLabel: domainNameLabel,
		}
	}

	if idleTimeout := raw["idle_timeout_in_minutes"].(int); idleTimeout > 0 {
		publicIPAddressConfig.Properties.IdleTimeoutInMinutes = pointer.To(int64(raw["idle_timeout_in_minutes"].(int)))
	}

	if publicIPPrefixID := raw["public_ip_prefix_id"].(string); publicIPPrefixID != "" {
		publicIPAddressConfig.Properties.PublicIPPrefix = &virtualmachinescalesets.SubResource{
			Id: pointer.To(publicIPPrefixID),
		}
	}

	return &publicIPAddressConfig
}

func ExpandVirtualMachineScaleSetNetworkInterfaceUpdate(input []any) (*[]virtualmachinescalesets.VirtualMachineScaleSetUpdateNetworkConfiguration, error) {
	output := make([]virtualmachinescalesets.VirtualMachineScaleSetUpdateNetworkConfiguration, 0)

	for _, v := range input {
		raw := v.(map[string]any)

		dnsServers := pluginsdk.ExpandStringSlice(raw["dns_servers"].([]any))

		ipConfigurations := make([]virtualmachinescalesets.VirtualMachineScaleSetUpdateIPConfiguration, 0)
		ipConfigurationsRaw := raw["ip_configuration"].([]any)
		for _, configV := range ipConfigurationsRaw {
			configRaw := configV.(map[string]any)
			ipConfiguration, err := ExpandVirtualMachineScaleSetIPConfigurationUpdate(configRaw)
			if err != nil {
				return nil, err
			}

			ipConfigurations = append(ipConfigurations, *ipConfiguration)
		}

		config := virtualmachinescalesets.VirtualMachineScaleSetUpdateNetworkConfiguration{
			Name: pointer.To(raw["name"].(string)),
			Properties: &virtualmachinescalesets.VirtualMachineScaleSetUpdateNetworkConfigurationProperties{
				DnsSettings: &virtualmachinescalesets.VirtualMachineScaleSetNetworkConfigurationDnsSettings{
					DnsServers: dnsServers,
				},
				EnableAcceleratedNetworking: pointer.To(raw["accelerated_networking_enabled"].(bool)),
				EnableIPForwarding:          pointer.To(raw["ip_forwarding_enabled"].(bool)),
				IPConfigurations:            &ipConfigurations,
				Primary:                     pointer.To(raw["primary"].(bool)),
			},
		}

		if auxiliaryMode := raw["auxiliary_mode"].(string); auxiliaryMode != "" {
			config.Properties.AuxiliaryMode = pointer.ToEnum[virtualmachinescalesets.NetworkInterfaceAuxiliaryMode](auxiliaryMode)
		}

		if auxiliarySku := raw["auxiliary_sku"].(string); auxiliarySku != "" {
			config.Properties.AuxiliarySku = pointer.ToEnum[virtualmachinescalesets.NetworkInterfaceAuxiliarySku](auxiliarySku)
		}

		if nsgId := raw["network_security_group_id"].(string); nsgId != "" {
			config.Properties.NetworkSecurityGroup = &virtualmachinescalesets.SubResource{
				Id: pointer.To(nsgId),
			}
		}

		output = append(output, config)
	}

	return &output, nil
}

func ExpandVirtualMachineScaleSetIPConfigurationUpdate(raw map[string]any) (*virtualmachinescalesets.VirtualMachineScaleSetUpdateIPConfiguration, error) {
	applicationGatewayBackendAddressPoolIdsRaw := raw["application_gateway_backend_address_pool_ids"].(*pluginsdk.Set).List()
	applicationGatewayBackendAddressPoolIds := ExpandIDsToSubResources(applicationGatewayBackendAddressPoolIdsRaw)

	applicationSecurityGroupIdsRaw := raw["application_security_group_ids"].(*pluginsdk.Set).List()
	applicationSecurityGroupIds := ExpandIDsToSubResources(applicationSecurityGroupIdsRaw)

	loadBalancerBackendAddressPoolIdsRaw := raw["load_balancer_backend_address_pool_ids"].(*pluginsdk.Set).List()
	loadBalancerBackendAddressPoolIds := ExpandIDsToSubResources(loadBalancerBackendAddressPoolIdsRaw)

	loadBalancerInboundNatPoolIdsRaw := raw["load_balancer_inbound_nat_rules_ids"].(*pluginsdk.Set).List()
	loadBalancerInboundNatPoolIds := ExpandIDsToSubResources(loadBalancerInboundNatPoolIdsRaw)

	primary := raw["primary"].(bool)
	version := virtualmachinescalesets.IPVersion(raw["version"].(string))

	if primary && version == virtualmachinescalesets.IPVersionIPvSix {
		return nil, errors.New("an IPv6 Primary IP Configuration is unsupported - instead add a IPv4 IP Configuration as the Primary and make the IPv6 IP Configuration the secondary")
	}

	ipConfiguration := virtualmachinescalesets.VirtualMachineScaleSetUpdateIPConfiguration{
		Name: pointer.To(raw["name"].(string)),
		Properties: &virtualmachinescalesets.VirtualMachineScaleSetUpdateIPConfigurationProperties{
			Primary:                               pointer.To(primary),
			PrivateIPAddressVersion:               pointer.To(version),
			ApplicationGatewayBackendAddressPools: applicationGatewayBackendAddressPoolIds,
			ApplicationSecurityGroups:             applicationSecurityGroupIds,
			LoadBalancerBackendAddressPools:       loadBalancerBackendAddressPoolIds,
			LoadBalancerInboundNatPools:           loadBalancerInboundNatPoolIds,
		},
	}

	if subnetId := raw["subnet_id"].(string); subnetId != "" {
		ipConfiguration.Properties.Subnet = &virtualmachinescalesets.ApiEntityReference{
			Id: pointer.To(subnetId),
		}
	}

	publicIPConfigsRaw := raw["public_ip_address"].([]any)
	if len(publicIPConfigsRaw) > 0 {
		publicIPConfigRaw := publicIPConfigsRaw[0].(map[string]any)
		ipConfiguration.Properties.PublicIPAddressConfiguration = ExpandVirtualMachineScaleSetPublicIPAddressUpdate(publicIPConfigRaw)
	}

	return &ipConfiguration, nil
}

func ExpandVirtualMachineScaleSetPublicIPAddressUpdate(raw map[string]any) *virtualmachinescalesets.VirtualMachineScaleSetUpdatePublicIPAddressConfiguration {
	publicIPAddressConfig := virtualmachinescalesets.VirtualMachineScaleSetUpdatePublicIPAddressConfiguration{
		Name:       pointer.To(raw["name"].(string)),
		Properties: &virtualmachinescalesets.VirtualMachineScaleSetUpdatePublicIPAddressConfigurationProperties{},
	}

	if domainNameLabel := raw["domain_name_label"].(string); domainNameLabel != "" {
		publicIPAddressConfig.Properties.DnsSettings = &virtualmachinescalesets.VirtualMachineScaleSetPublicIPAddressConfigurationDnsSettings{
			DomainNameLabel: domainNameLabel,
		}
	}

	if idleTimeout := raw["idle_timeout_in_minutes"].(int); idleTimeout > 0 {
		publicIPAddressConfig.Properties.IdleTimeoutInMinutes = pointer.To(int64(raw["idle_timeout_in_minutes"].(int)))
	}

	if publicIPPrefixID := raw["public_ip_prefix_id"].(string); publicIPPrefixID != "" {
		publicIPAddressConfig.Properties.PublicIPPrefix = &virtualmachinescalesets.SubResource{
			Id: pointer.To(publicIPPrefixID),
		}
	}

	return &publicIPAddressConfig
}

func FlattenVirtualMachineScaleSetNetworkInterface(input *[]virtualmachinescalesets.VirtualMachineScaleSetNetworkConfiguration) []any {
	if input == nil {
		return []any{}
	}

	results := make([]any, 0)
	for _, v := range *input {
		var auxiliaryMode, auxiliarySku, networkSecurityGroupId string
		var enableAcceleratedNetworking, enableIPForwarding, primary bool
		var dnsServers, ipConfigurations []any
		if props := v.Properties; props != nil {
			if props.AuxiliaryMode != nil && *props.AuxiliaryMode != virtualmachinescalesets.NetworkInterfaceAuxiliaryModeNone {
				auxiliaryMode = pointer.FromEnum(props.AuxiliaryMode)
			}
			if props.AuxiliarySku != nil && *props.AuxiliarySku != virtualmachinescalesets.NetworkInterfaceAuxiliarySkuNone {
				auxiliarySku = pointer.FromEnum(props.AuxiliarySku)
			}
			if props.NetworkSecurityGroup != nil && props.NetworkSecurityGroup.Id != nil {
				networkSecurityGroupId = *props.NetworkSecurityGroup.Id
			}
			if props.EnableAcceleratedNetworking != nil {
				enableAcceleratedNetworking = *props.EnableAcceleratedNetworking
			}
			if props.EnableIPForwarding != nil {
				enableIPForwarding = *props.EnableIPForwarding
			}
			if props.Primary != nil {
				primary = *props.Primary
			}

			if settings := props.DnsSettings; settings != nil {
				dnsServers = pluginsdk.FlattenSlice(props.DnsSettings.DnsServers)
			}

			for _, configRaw := range props.IPConfigurations {
				config := FlattenVirtualMachineScaleSetIPConfiguration(configRaw)
				ipConfigurations = append(ipConfigurations, config)
			}

			results = append(results, map[string]any{
				"name":                           v.Name,
				"auxiliary_mode":                 auxiliaryMode,
				"auxiliary_sku":                  auxiliarySku,
				"dns_servers":                    dnsServers,
				"accelerated_networking_enabled": enableAcceleratedNetworking,
				"ip_forwarding_enabled":          enableIPForwarding,
				"ip_configuration":               ipConfigurations,
				"network_security_group_id":      networkSecurityGroupId,
				"primary":                        primary,
			})
		}
	}

	return results
}

func FlattenVirtualMachineScaleSetIPConfiguration(input virtualmachinescalesets.VirtualMachineScaleSetIPConfiguration) map[string]any {
	var subnetId string
	var primary bool
	var publicIPAddresses []any

	if props := input.Properties; props != nil {
		if props.Subnet != nil && props.Subnet.Id != nil {
			subnetId = *props.Subnet.Id
		}

		if props.Primary != nil {
			primary = *props.Primary
		}

		if props.PublicIPAddressConfiguration != nil {
			publicIPAddresses = append(publicIPAddresses, FlattenVirtualMachineScaleSetPublicIPAddress(*props.PublicIPAddressConfiguration))
		}

		applicationGatewayBackendAddressPoolIds := FlattenSubResourcesToIDs(props.ApplicationGatewayBackendAddressPools)
		applicationSecurityGroupIds := FlattenSubResourcesToIDs(props.ApplicationSecurityGroups)
		loadBalancerBackendAddressPoolIds := FlattenSubResourcesToIDs(props.LoadBalancerBackendAddressPools)
		loadBalancerInboundNatRuleIds := FlattenSubResourcesToIDs(props.LoadBalancerInboundNatPools)

		return map[string]any{
			"name":              input.Name,
			"primary":           primary,
			"public_ip_address": publicIPAddresses,
			"subnet_id":         subnetId,
			"version":           pointer.FromEnum(props.PrivateIPAddressVersion),
			"application_gateway_backend_address_pool_ids": applicationGatewayBackendAddressPoolIds,
			"application_security_group_ids":               applicationSecurityGroupIds,
			"load_balancer_backend_address_pool_ids":       loadBalancerBackendAddressPoolIds,
			"load_balancer_inbound_nat_rules_ids":          loadBalancerInboundNatRuleIds,
		}
	}
	return map[string]any{}
}

func FlattenVirtualMachineScaleSetPublicIPAddress(input virtualmachinescalesets.VirtualMachineScaleSetPublicIPAddressConfiguration) map[string]any {
	ipTags := make([]any, 0)
	var domainNameLabel, publicIPPrefixId, version string
	var idleTimeoutInMinutes int

	if props := input.Properties; props != nil {
		if props.IPTags != nil {
			for _, rawTag := range *props.IPTags {
				var tag, tagType string

				if rawTag.IPTagType != nil {
					tagType = *rawTag.IPTagType
				}

				if rawTag.Tag != nil {
					tag = *rawTag.Tag
				}

				ipTags = append(ipTags, map[string]any{
					"tag":  tag,
					"type": tagType,
				})
			}
		}
		if props.DnsSettings != nil {
			domainNameLabel = props.DnsSettings.DomainNameLabel
		}

		if props.PublicIPPrefix != nil && props.PublicIPPrefix.Id != nil {
			publicIPPrefixId = *props.PublicIPPrefix.Id
		}

		if props.PublicIPAddressVersion != nil {
			version = pointer.FromEnum(props.PublicIPAddressVersion)
		}

		if props.IdleTimeoutInMinutes != nil {
			idleTimeoutInMinutes = int(*props.IdleTimeoutInMinutes)
		}
	}

	return map[string]any{
		"name":                    input.Name,
		"domain_name_label":       domainNameLabel,
		"idle_timeout_in_minutes": idleTimeoutInMinutes,
		"ip_tag":                  ipTags,
		"public_ip_prefix_id":     publicIPPrefixId,
		"version":                 version,
	}
}

func VirtualMachineScaleSetDataDiskSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		// TODO: does this want to be a Set?
		Type:     pluginsdk.TypeList,
		Optional: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Data Disk.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"caching": {
					Description:  "The type of Caching which should be used for this Data Disk.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringInSlice(virtualmachinescalesets.PossibleValuesForCachingTypes(), false),
				},

				"create_option": {
					Description: "The create option which should be used for this Data Disk. (`FromImage` should only be used if the source image includes data disks).",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					Default:     string(virtualmachinescalesets.DiskCreateOptionTypesEmpty),
					ValidateFunc: validation.StringInSlice([]string{
						string(virtualmachinescalesets.DiskCreateOptionTypesEmpty),
						string(virtualmachinescalesets.DiskCreateOptionTypesFromImage),
					}, false),
				},

				"disk_encryption_set_id": {
					Description: "The ID of the Disk Encryption Set which should be used to encrypt this Data Disk.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					// whilst the API allows updating this value, it's never actually set at Azure's end
					// presumably this'll take effect once key rotation is supported a few months post-GA?
					// however for now let's make this ForceNew since it can't be (successfully) updated
					ForceNew:     true,
					ValidateFunc: validation.AsGeneratedID(commonids.ParseDiskEncryptionSetIDInsensitively),
				},

				"disk_size_gb": {
					Description:  "The size of the Data Disk which should be created.",
					Type:         pluginsdk.TypeInt,
					Required:     true,
					ValidateFunc: validation.IntBetween(1, 32767),
				},

				"lun": {
					Description:  "The Logical Unit Number of the Data Disk, which must be unique within the Virtual Machine.",
					Type:         pluginsdk.TypeInt,
					Required:     true,
					ValidateFunc: validation.IntBetween(0, 2000), // TODO: confirm upper bounds
				},

				"storage_account_type": {
					Description:  "The Type of Storage Account which should back this Data Disk.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringInSlice(virtualmachinescalesets.PossibleValuesForStorageAccountTypes(), false),
				},

				"write_accelerator_enabled": {
					Description: "Whether Write Accelerator should be enabled for this Data Disk.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},

				"disk_iops_read_write": {
					Description: "The Read-Write IOPS for this Data Disk. Only settable when `storage_account_type` is `PremiumV2_LRS` or `UltraSSD_LRS`.",
					Type:        pluginsdk.TypeInt,
					Optional:    true,
					// Note: O+C because Azure assigns IOPS based on disk size when not specified
					Computed:     true,
					ValidateFunc: validation.IntAtLeast(1),
				},

				"disk_mbps_read_write": {
					Description: "The bandwidth in MB per second for this Data Disk. Only settable when `storage_account_type` is `PremiumV2_LRS` or `UltraSSD_LRS`.",
					Type:        pluginsdk.TypeInt,
					Optional:    true,
					// Note: O+C because Azure assigns throughput based on disk size when not specified
					Computed:     true,
					ValidateFunc: validation.IntAtLeast(1),
				},
			},
		},
	}
}

func ExpandVirtualMachineScaleSetDataDisk(input []any, ultraSSDEnabled bool) (*[]virtualmachinescalesets.VirtualMachineScaleSetDataDisk, error) {
	disks := make([]virtualmachinescalesets.VirtualMachineScaleSetDataDisk, 0)

	for _, v := range input {
		raw := v.(map[string]any)

		storageAccountType := virtualmachinescalesets.StorageAccountTypes(raw["storage_account_type"].(string))
		disk := virtualmachinescalesets.VirtualMachineScaleSetDataDisk{
			Caching:    pointer.ToEnum[virtualmachinescalesets.CachingTypes](raw["caching"].(string)),
			DiskSizeGB: pointer.To(int64(raw["disk_size_gb"].(int))),
			Lun:        int64(raw["lun"].(int)),
			ManagedDisk: &virtualmachinescalesets.VirtualMachineScaleSetManagedDiskParameters{
				StorageAccountType: pointer.To(storageAccountType),
			},
			WriteAcceleratorEnabled: pointer.To(raw["write_accelerator_enabled"].(bool)),
			CreateOption:            virtualmachinescalesets.DiskCreateOptionTypes(raw["create_option"].(string)),
		}

		if name := raw["name"]; name != nil && name.(string) != "" {
			disk.Name = pointer.To(name.(string))
		}

		if id := raw["disk_encryption_set_id"].(string); id != "" {
			disk.ManagedDisk.DiskEncryptionSet = &virtualmachinescalesets.SubResource{
				Id: pointer.To(id),
			}
		}

		iops, mbps := raw["disk_iops_read_write"].(int), raw["disk_mbps_read_write"].(int)

		if !ultraSSDEnabled && storageAccountType != virtualmachinescalesets.StorageAccountTypesPremiumVTwoLRS {
			if iops > 0 {
				return nil, errors.New("`disk_iops_read_write` can only be set when `storage_account_type` is set to `PremiumV2_LRS` or `UltraSSD_LRS`")
			}

			if mbps > 0 {
				return nil, errors.New("`disk_mbps_read_write` can only be set when `storage_account_type` is set to `PremiumV2_LRS` or `UltraSSD_LRS`")
			}
		}

		// Do not set value unless value is greater than 0 - issue 15516
		if iops > 0 {
			disk.DiskIOPSReadWrite = pointer.To(int64(iops))
		}

		// Do not set value unless value is greater than 0 - issue 15516
		if mbps > 0 {
			disk.DiskMBpsReadWrite = pointer.To(int64(mbps))
		}

		disks = append(disks, disk)
	}

	return &disks, nil
}

func FlattenVirtualMachineScaleSetDataDisk(input *[]virtualmachinescalesets.VirtualMachineScaleSetDataDisk) []any {
	if input == nil {
		return []any{}
	}

	output := make([]any, 0)

	for _, v := range *input {
		name := pointer.From(v.Name)

		diskSizeGb := 0
		if v.DiskSizeGB != nil && *v.DiskSizeGB != 0 {
			diskSizeGb = int(*v.DiskSizeGB)
		}

		storageAccountType := ""
		diskEncryptionSetId := ""
		if v.ManagedDisk != nil {
			storageAccountType = pointer.FromEnum(v.ManagedDisk.StorageAccountType)
			if v.ManagedDisk.DiskEncryptionSet != nil && v.ManagedDisk.DiskEncryptionSet.Id != nil {
				diskEncryptionSetId = *v.ManagedDisk.DiskEncryptionSet.Id
			}
		}

		writeAcceleratorEnabled := pointer.From(v.WriteAcceleratorEnabled)

		iops := 0
		if v.DiskIOPSReadWrite != nil {
			iops = int(*v.DiskIOPSReadWrite)
		}

		mbps := 0
		if v.DiskMBpsReadWrite != nil {
			mbps = int(*v.DiskMBpsReadWrite)
		}

		dataDisk := map[string]any{
			"name":                      name,
			"caching":                   pointer.FromEnum(v.Caching),
			"create_option":             string(v.CreateOption),
			"lun":                       v.Lun,
			"disk_encryption_set_id":    diskEncryptionSetId,
			"disk_size_gb":              diskSizeGb,
			"storage_account_type":      storageAccountType,
			"disk_iops_read_write":      iops,
			"disk_mbps_read_write":      mbps,
			"write_accelerator_enabled": writeAcceleratorEnabled,
		}

		output = append(output, dataDisk)
	}

	return output
}

func VirtualMachineScaleSetOSDiskSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Required: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"caching": {
					Description:  "The Type of Caching which should be used for the Internal OS Disk.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringInSlice(virtualmachinescalesets.PossibleValuesForCachingTypes(), false),
				},
				"storage_account_type": {
					Description: "The Type of Storage Account which should back the Internal OS Disk.",
					Type:        pluginsdk.TypeString,
					Required:    true,
					// whilst this appears in the Update block the API returns this when changing:
					// Changing property 'osDisk.managedDisk.storageAccountType' is not allowed
					ForceNew: true,
					ValidateFunc: validation.StringInSlice([]string{
						// note: OS Disks don't support Ultra SSDs or PremiumV2_LRS
						string(virtualmachinescalesets.StorageAccountTypesPremiumLRS),
						string(virtualmachinescalesets.StorageAccountTypesPremiumZRS),
						string(virtualmachinescalesets.StorageAccountTypesStandardLRS),
						string(virtualmachinescalesets.StorageAccountTypesStandardSSDLRS),
						string(virtualmachinescalesets.StorageAccountTypesStandardSSDZRS),
					}, false),
				},

				"diff_disk_settings": {
					Type:     pluginsdk.TypeList,
					Optional: true,
					ForceNew: true,
					MaxItems: 1,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"option": {
								Description:  "The Ephemeral Disk Settings for the OS Disk.",
								Type:         pluginsdk.TypeString,
								Required:     true,
								ForceNew:     true,
								ValidateFunc: validation.StringInSlice(virtualmachinescalesets.PossibleValuesForDiffDiskOptions(), false),
							},
							"placement": {
								Description:  "Where to store the Ephemeral Disk.",
								Type:         pluginsdk.TypeString,
								Optional:     true,
								ForceNew:     true,
								Default:      string(virtualmachinescalesets.DiffDiskPlacementCacheDisk),
								ValidateFunc: validation.StringInSlice(virtualmachinescalesets.PossibleValuesForDiffDiskPlacement(), false),
							},
						},
					},
				},

				"disk_encryption_set_id": {
					Description: "The ID of the Disk Encryption Set which should be used to encrypt this OS Disk.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					// whilst the API allows updating this value, it's never actually set at Azure's end
					// presumably this'll take effect once key rotation is supported a few months post-GA?
					// however for now let's make this ForceNew since it can't be (successfully) updated
					ForceNew:      true,
					ValidateFunc:  validation.AsGeneratedID(commonids.ParseDiskEncryptionSetIDInsensitively),
					ConflictsWith: []string{"os_disk.0.secure_vm_disk_encryption_set_id"},
				},

				"disk_size_gb": {
					Description: "The Size of the Internal OS Disk in GB, if you wish to vary from the size used in the image this Virtual Machine Scale Set is sourced from.",
					Type:        pluginsdk.TypeInt,
					Optional:    true,
					// Note: O+C because Azure computes disk size when not specified
					Computed:     true,
					ValidateFunc: validation.IntBetween(0, 4095),
				},

				"secure_vm_disk_encryption_set_id": {
					Description:   "The ID of the Disk Encryption Set which should be used to Encrypt the OS Disk when the Virtual Machine Scale Set is Confidential VMSS.",
					Type:          pluginsdk.TypeString,
					Optional:      true,
					ForceNew:      true,
					ValidateFunc:  validation.AsGeneratedID(commonids.ParseDiskEncryptionSetIDInsensitively),
					ConflictsWith: []string{"os_disk.0.disk_encryption_set_id"},
				},

				"security_encryption_type": {
					Description: "Encryption Type when the Virtual Machine Scale Set is Confidential VMSS.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					ForceNew:    true,
					ValidateFunc: validation.StringInSlice([]string{
						string(virtualmachinescalesets.SecurityEncryptionTypesVMGuestStateOnly),
						string(virtualmachinescalesets.SecurityEncryptionTypesDiskWithVMGuestState),
					}, false),
				},

				"write_accelerator_enabled": {
					Description: "Whether Write Accelerator should be Enabled for this OS Disk.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},
			},
		},
	}
}

func ExpandVirtualMachineScaleSetOSDisk(input []any, osType virtualmachinescalesets.OperatingSystemTypes) (*virtualmachinescalesets.VirtualMachineScaleSetOSDisk, error) {
	raw := input[0].(map[string]any)
	caching := raw["caching"].(string)
	disk := virtualmachinescalesets.VirtualMachineScaleSetOSDisk{
		Caching: pointer.ToEnum[virtualmachinescalesets.CachingTypes](caching),
		ManagedDisk: &virtualmachinescalesets.VirtualMachineScaleSetManagedDiskParameters{
			StorageAccountType: pointer.ToEnum[virtualmachinescalesets.StorageAccountTypes](raw["storage_account_type"].(string)),
		},
		WriteAcceleratorEnabled: pointer.To(raw["write_accelerator_enabled"].(bool)),

		// these have to be hard-coded so there's no point exposing them
		CreateOption: virtualmachinescalesets.DiskCreateOptionTypesFromImage,
		OsType:       pointer.To(osType),
	}

	securityEncryptionType := raw["security_encryption_type"].(string)
	if securityEncryptionType != "" {
		disk.ManagedDisk.SecurityProfile = &virtualmachinescalesets.VMDiskSecurityProfile{
			SecurityEncryptionType: pointer.ToEnum[virtualmachinescalesets.SecurityEncryptionTypes](securityEncryptionType),
		}
	}
	if secureVMDiskEncryptionId := raw["secure_vm_disk_encryption_set_id"].(string); secureVMDiskEncryptionId != "" {
		if virtualmachinescalesets.SecurityEncryptionTypesDiskWithVMGuestState != virtualmachinescalesets.SecurityEncryptionTypes(securityEncryptionType) {
			return nil, errors.New("`secure_vm_disk_encryption_set_id` can only be specified when `security_encryption_type` is set to `DiskWithVMGuestState`")
		}
		disk.ManagedDisk.SecurityProfile.DiskEncryptionSet = &virtualmachinescalesets.SubResource{
			Id: pointer.To(secureVMDiskEncryptionId),
		}
	}

	if diskEncryptionSetId := raw["disk_encryption_set_id"].(string); diskEncryptionSetId != "" {
		disk.ManagedDisk.DiskEncryptionSet = &virtualmachinescalesets.SubResource{
			Id: pointer.To(diskEncryptionSetId),
		}
	}

	if osDiskSize := raw["disk_size_gb"].(int); osDiskSize > 0 {
		disk.DiskSizeGB = pointer.To(int64(osDiskSize))
	}

	if diffDiskSettingsRaw := raw["diff_disk_settings"].([]any); len(diffDiskSettingsRaw) > 0 {
		if caching != string(virtualmachinescalesets.CachingTypesReadOnly) {
			// Restriction per https://learn.microsoft.com/azure/virtual-machines/ephemeral-os-disks-deploy#vm-template-deployment
			return nil, errors.New("`diff_disk_settings` can only be set when `caching` is set to `ReadOnly`")
		}

		diffDiskRaw := diffDiskSettingsRaw[0].(map[string]any)
		disk.DiffDiskSettings = &virtualmachinescalesets.DiffDiskSettings{
			Option:    pointer.ToEnum[virtualmachinescalesets.DiffDiskOptions](diffDiskRaw["option"].(string)),
			Placement: pointer.ToEnum[virtualmachinescalesets.DiffDiskPlacement](diffDiskRaw["placement"].(string)),
		}
	}

	return &disk, nil
}

func ExpandVirtualMachineScaleSetOSDiskUpdate(input []any) *virtualmachinescalesets.VirtualMachineScaleSetUpdateOSDisk {
	raw := input[0].(map[string]any)
	disk := virtualmachinescalesets.VirtualMachineScaleSetUpdateOSDisk{
		Caching: pointer.ToEnum[virtualmachinescalesets.CachingTypes](raw["caching"].(string)),
		ManagedDisk: &virtualmachinescalesets.VirtualMachineScaleSetManagedDiskParameters{
			StorageAccountType: pointer.ToEnum[virtualmachinescalesets.StorageAccountTypes](raw["storage_account_type"].(string)),
		},
		WriteAcceleratorEnabled: pointer.To(raw["write_accelerator_enabled"].(bool)),
	}

	if diskEncryptionSetId := raw["disk_encryption_set_id"].(string); diskEncryptionSetId != "" {
		disk.ManagedDisk.DiskEncryptionSet = &virtualmachinescalesets.SubResource{
			Id: pointer.To(diskEncryptionSetId),
		}
	}

	if osDiskSize := raw["disk_size_gb"].(int); osDiskSize > 0 {
		disk.DiskSizeGB = pointer.To(int64(osDiskSize))
	}

	return &disk
}

func FlattenVirtualMachineScaleSetOSDisk(input *virtualmachinescalesets.VirtualMachineScaleSetOSDisk) []any {
	if input == nil {
		return []any{}
	}

	diffDiskSettings := make([]any, 0)
	if input.DiffDiskSettings != nil {
		diffDiskSettings = append(diffDiskSettings, map[string]any{
			"option":    pointer.FromEnum(input.DiffDiskSettings.Option),
			"placement": pointer.FromEnum(input.DiffDiskSettings.Placement),
		})
	}

	diskSizeGb := 0
	if input.DiskSizeGB != nil && *input.DiskSizeGB != 0 {
		diskSizeGb = int(*input.DiskSizeGB)
	}

	storageAccountType := ""
	diskEncryptionSetId := ""
	secureVMDiskEncryptionSetId := ""
	securityEncryptionType := ""
	if input.ManagedDisk != nil {
		storageAccountType = pointer.FromEnum(input.ManagedDisk.StorageAccountType)
		if input.ManagedDisk.DiskEncryptionSet != nil && input.ManagedDisk.DiskEncryptionSet.Id != nil {
			diskEncryptionSetId = *input.ManagedDisk.DiskEncryptionSet.Id
		}

		if securityProfile := input.ManagedDisk.SecurityProfile; securityProfile != nil {
			securityEncryptionType = pointer.FromEnum(securityProfile.SecurityEncryptionType)
			if securityProfile.DiskEncryptionSet != nil && securityProfile.DiskEncryptionSet.Id != nil {
				secureVMDiskEncryptionSetId = *securityProfile.DiskEncryptionSet.Id
			}
		}
	}

	writeAcceleratorEnabled := pointer.From(input.WriteAcceleratorEnabled)

	return []any{
		map[string]any{
			"caching":                          pointer.FromEnum(input.Caching),
			"disk_size_gb":                     diskSizeGb,
			"diff_disk_settings":               diffDiskSettings,
			"storage_account_type":             storageAccountType,
			"write_accelerator_enabled":        writeAcceleratorEnabled,
			"disk_encryption_set_id":           diskEncryptionSetId,
			"secure_vm_disk_encryption_set_id": secureVMDiskEncryptionSetId,
			"security_encryption_type":         securityEncryptionType,
		},
	}
}

func VirtualMachineScaleSetAutomatedOSUpgradePolicySchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Description: "This can only be specified when `upgrade_mode` is set to either `Automatic` or `Rolling`.",
		Type:        pluginsdk.TypeList,
		Optional:    true,
		MaxItems:    1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				// TODO: should these be optional + defaulted?
				"automatic_rollback_enabled": {
					Description: "Whether automatic rollbacks are enabled.",
					Type:        pluginsdk.TypeBool,
					Required:    true,
				},
				"automatic_os_upgrade_enabled": {
					Description: "Whether to automatically apply OS upgrades in a rolling fashion when a newer version of the OS image becomes available.",
					Type:        pluginsdk.TypeBool,
					Required:    true,
				},
			},
		},
	}
}

func ExpandVirtualMachineScaleSetAutomaticUpgradePolicy(input []any, useRollingUpgradePolicy bool) *virtualmachinescalesets.AutomaticOSUpgradePolicy {
	if len(input) == 0 {
		return nil
	}

	raw := input[0].(map[string]any)
	return &virtualmachinescalesets.AutomaticOSUpgradePolicy{
		DisableAutomaticRollback: pointer.To(!raw["automatic_rollback_enabled"].(bool)),
		EnableAutomaticOSUpgrade: pointer.To(raw["automatic_os_upgrade_enabled"].(bool)),
		UseRollingUpgradePolicy:  pointer.To(useRollingUpgradePolicy),
	}
}

func FlattenVirtualMachineScaleSetAutomaticOSUpgradePolicy(input *virtualmachinescalesets.AutomaticOSUpgradePolicy) []any {
	if input == nil {
		return []any{}
	}

	return []any{
		map[string]any{
			"automatic_rollback_enabled":   !pointer.From(input.DisableAutomaticRollback),
			"automatic_os_upgrade_enabled": pointer.From(input.EnableAutomaticOSUpgrade),
		},
	}
}

func VirtualMachineScaleSetRollingUpgradePolicySchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		ForceNew: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"cross_zone_upgrades_enabled": {
					Description: "Whether the Virtual Machine Scale Set should ignore the Azure Zone boundaries when constructing upgrade batches.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
				},
				"max_batch_instance_percent": {
					Description: "The maximum percent of total Virtual Machine instances that will be upgraded simultaneously by the rolling upgrade in one batch. As this is a maximum, unhealthy instances in previous or future batches can cause the percentage of instances in a batch to decrease to ensure higher reliability.",
					Type:        pluginsdk.TypeInt,
					Required:    true,
				},
				"max_unhealthy_instance_percent": {
					Description: "The maximum percentage of the total Virtual Machine instances in the scale set that can be simultaneously unhealthy, either as a result of being upgraded, or by being found in an unhealthy state by the Virtual Machine health checks before the rolling upgrade aborts. This constraint will be checked before starting any batch.",
					Type:        pluginsdk.TypeInt,
					Required:    true,
				},
				"max_unhealthy_upgraded_instance_percent": {
					Description: "The maximum percentage of upgraded Virtual Machine instances that can be found to be in an unhealthy state. This check will happen after each batch is upgraded. If this percentage is ever exceeded, the rolling update aborts.",
					Type:        pluginsdk.TypeInt,
					Required:    true,
				},
				"pause_time_between_batches": {
					Description:  "The wait time between completing the update for all Virtual Machines in one batch and starting the next batch. The time duration should be specified in ISO 8601 format.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.ISO8601Duration,
				},
				"prioritize_unhealthy_instances_enabled": {
					Description: "Upgrade all unhealthy instances in a scale set before any healthy instances.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
				},
				"maximum_surge_instances_enabled": {
					Description: "Create new Virtual Machines to upgrade the scale set, rather than updating the existing Virtual Machines. Existing Virtual Machines will be deleted once the new Virtual Machines are created for each batch.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
				},
			},
		},
	}
}

func ExpandVirtualMachineScaleSetRollingUpgradePolicy(input []any, isZonal, overProvision bool) (*virtualmachinescalesets.RollingUpgradePolicy, error) {
	if len(input) == 0 {
		return nil, nil
	}

	raw := input[0].(map[string]any)

	rollingUpgradePolicy := &virtualmachinescalesets.RollingUpgradePolicy{
		MaxBatchInstancePercent:             pointer.To(int64(raw["max_batch_instance_percent"].(int))),
		MaxUnhealthyInstancePercent:         pointer.To(int64(raw["max_unhealthy_instance_percent"].(int))),
		MaxUnhealthyUpgradedInstancePercent: pointer.To(int64(raw["max_unhealthy_upgraded_instance_percent"].(int))),
		PauseTimeBetweenBatches:             pointer.To(raw["pause_time_between_batches"].(string)),
		PrioritizeUnhealthyInstances:        pointer.To(raw["prioritize_unhealthy_instances_enabled"].(bool)),
		MaxSurge:                            pointer.To(raw["maximum_surge_instances_enabled"].(bool)),
	}

	enableCrossZoneUpgrade := raw["cross_zone_upgrades_enabled"].(bool)
	if isZonal {
		// EnableCrossZoneUpgrade can only be set when for zonal scale set
		rollingUpgradePolicy.EnableCrossZoneUpgrade = pointer.To(enableCrossZoneUpgrade)
	} else if enableCrossZoneUpgrade {
		return nil, errors.New("`rolling_upgrade_policy.0.cross_zone_upgrades_enabled` can only be set to `true` when `zones` is specified")
	}

	maxSurge := raw["maximum_surge_instances_enabled"].(bool)
	if overProvision && maxSurge {
		// MaxSurge can only be set when overprovision is set to false
		return nil, errors.New("`rolling_upgrade_policy.0.maximum_surge_instances_enabled` can only be set to `true` when `overprovision` is disabled (set to `false`)")
	}

	return rollingUpgradePolicy, nil
}

func FlattenVirtualMachineScaleSetRollingUpgradePolicy(input *virtualmachinescalesets.RollingUpgradePolicy) []any {
	if input == nil {
		return []any{}
	}

	enableCrossZoneUpgrade := pointer.From(input.EnableCrossZoneUpgrade)

	maxBatchInstancePercent := 0
	if input.MaxBatchInstancePercent != nil {
		maxBatchInstancePercent = int(*input.MaxBatchInstancePercent)
	}

	maxUnhealthyInstancePercent := 0
	if input.MaxUnhealthyInstancePercent != nil {
		maxUnhealthyInstancePercent = int(*input.MaxUnhealthyInstancePercent)
	}

	maxUnhealthyUpgradedInstancePercent := 0
	if input.MaxUnhealthyUpgradedInstancePercent != nil {
		maxUnhealthyUpgradedInstancePercent = int(*input.MaxUnhealthyUpgradedInstancePercent)
	}

	pauseTimeBetweenBatches := pointer.From(input.PauseTimeBetweenBatches)

	prioritizeUnhealthyInstances := pointer.From(input.PrioritizeUnhealthyInstances)

	maxSurge := pointer.From(input.MaxSurge)

	return []any{
		map[string]any{
			"cross_zone_upgrades_enabled":             enableCrossZoneUpgrade,
			"max_batch_instance_percent":              maxBatchInstancePercent,
			"max_unhealthy_instance_percent":          maxUnhealthyInstancePercent,
			"max_unhealthy_upgraded_instance_percent": maxUnhealthyUpgradedInstancePercent,
			"pause_time_between_batches":              pauseTimeBetweenBatches,
			"prioritize_unhealthy_instances_enabled":  prioritizeUnhealthyInstances,
			"maximum_surge_instances_enabled":         maxSurge,
		},
	}
}

func VirtualMachineScaleSetTerminationNotificationSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		Computed: true, // azignore:AZS007 - pre-existing violation
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"enabled": {
					Description: "Whether the termination notification should be enabled on this Virtual Machine Scale Set.",
					Type:        pluginsdk.TypeBool,
					Required:    true,
				},
				"timeout": {
					Description:  "Length of time (in minutes, between 5 and 15) a notification to be sent to the VM on the instance metadata server till the VM gets deleted. The time duration should be specified in ISO 8601 format.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Default:      "PT5M",
					ValidateFunc: validation.ISO8601DurationBetween("PT5M", "PT15M"),
				},
			},
		},
	}
}

func ExpandVirtualMachineScaleSetScheduledEventsProfile(input []any) *virtualmachinescalesets.ScheduledEventsProfile {
	if len(input) == 0 {
		return nil
	}

	raw := input[0].(map[string]any)

	return &virtualmachinescalesets.ScheduledEventsProfile{
		TerminateNotificationProfile: &virtualmachinescalesets.TerminateNotificationProfile{
			Enable:           pointer.To(raw["enabled"].(bool)),
			NotBeforeTimeout: pointer.To(raw["timeout"].(string)),
		},
	}
}

func FlattenVirtualMachineScaleSetScheduledEventsProfile(input *virtualmachinescalesets.ScheduledEventsProfile) []any {
	// if enabled is set to false, there will be no ScheduledEventsProfile in response, to avoid plan non empty when
	// a user explicitly set enabled to false, we need to assign a default block to this field

	enabled := false
	if input != nil && input.TerminateNotificationProfile != nil && input.TerminateNotificationProfile.Enable != nil {
		enabled = *input.TerminateNotificationProfile.Enable
	}

	timeout := "PT5M"
	if input != nil && input.TerminateNotificationProfile != nil && input.TerminateNotificationProfile.NotBeforeTimeout != nil {
		timeout = *input.TerminateNotificationProfile.NotBeforeTimeout
	}

	return []any{
		map[string]any{
			"enabled": enabled,
			"timeout": timeout,
		},
	}
}

func VirtualMachineScaleSetAutomaticRepairsPolicySchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Description: "To enable the automatic instance repair, this Virtual Machine Scale Set must have a valid `health_probe_id` or an [Application Health Extension](https://learn.microsoft.com/azure/virtual-machine-scale-sets/virtual-machine-scale-sets-health-extension).",
		Type:        pluginsdk.TypeList,
		Optional:    true,
		Computed:    true, // azignore:AZS007 - pre-existing violation
		MaxItems:    1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"enabled": {
					Description: "Whether the automatic instance repair should be enabled on this Virtual Machine Scale Set.",
					Type:        pluginsdk.TypeBool,
					Required:    true,
				},
				"grace_period": {
					Description: "Amount of time for which automatic repairs will be delayed. The grace period starts right after the VM is found unhealthy. The time duration should be specified in `ISO 8601` format (e.g. `PT10M` to `PT90M`).",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					// NOTE: O+C 'grace_period' and 'action' will always return a value once they've been set.
					Computed:     true,
					ValidateFunc: validation.ISO8601DurationBetween("PT10M", "PT90M"),
				},
				"action": {
					Description:  "The repair action that will be used for repairing unhealthy Virtual Machines in the scale set.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Computed:     true, // azignore:AZS007 - pre-existing violation
					ValidateFunc: validation.StringInSlice(virtualmachinescalesets.PossibleValuesForRepairAction(), false),
				},
			},
		},
	}
}

func ExpandVirtualMachineScaleSetAutomaticRepairsPolicy(input []any) *virtualmachinescalesets.AutomaticRepairsPolicy {
	if len(input) == 0 {
		return nil
	}

	v := input[0].(map[string]any)

	result := virtualmachinescalesets.AutomaticRepairsPolicy{}

	result.Enabled = pointer.To(v["enabled"].(bool))
	result.GracePeriod = pointer.To(v["grace_period"].(string))

	if v["action"].(string) != "" {
		result.RepairAction = pointer.ToEnum[virtualmachinescalesets.RepairAction](v["action"].(string))
	}

	return &result
}

func FlattenVirtualMachineScaleSetAutomaticRepairsPolicy(input *virtualmachinescalesets.AutomaticRepairsPolicy) []any {
	results := make([]any, 0)
	if input == nil {
		return results
	}

	result := make(map[string]any)

	result["enabled"] = pointer.From(input.Enabled)
	result["grace_period"] = pointer.From(input.GracePeriod)
	result["action"] = pointer.From(input.RepairAction)

	return append(results, result)
}

func VirtualMachineScaleSetExtensionsSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeSet,
		Optional: true,
		Computed: true, // azignore:AZS007 - pre-existing violation
		Set:      VirtualMachineScaleSetExtensionHash,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name for the Virtual Machine Scale Set Extension.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"publisher": {
					Description:  "The Publisher of the Extension.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"type": {
					Description:  "The Type of the Extension.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"type_handler_version": {
					Description:  "The version of the extension to use, available versions can be found using the Azure CLI.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"auto_upgrade_minor_version": {
					Description: "Whether the latest version of the Extension should be used at Deployment Time, if one is available. This won't auto-update the extension on existing installation.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     true,
				},

				"automatic_upgrade_enabled": {
					Description: "Whether the Extension should be automatically updated whenever the Publisher releases a new version of this VM Extension.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},

				"force_update_tag": {
					Description: "A value which, when different to the previous value can be used to force-run the Extension even if the Extension Configuration hasn't changed.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
				},

				"protected_settings": {
					Description:  "A JSON String which specifies Sensitive Settings (such as Passwords) for the Extension.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Sensitive:    true,
					ValidateFunc: validation.StringIsJSON,
				},

				// Need to check `protected_settings_from_key_vault` conflicting with `protected_settings` in iteration
				"protected_settings_from_key_vault": ProtectedSettingsFromKeyVaultSchema(false),

				"provision_after_extensions": {
					Description: "An ordered list of Extension names which this should be provisioned after.",
					Type:        pluginsdk.TypeList,
					Optional:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"settings": {
					Description:      "A JSON String which specifies Settings for the Extension.",
					Type:             pluginsdk.TypeString,
					Optional:         true,
					ValidateFunc:     validation.StringIsJSON,
					DiffSuppressFunc: pluginsdk.SuppressJsonDiff,
				},
			},
		},
	}
}

func VirtualMachineScaleSetExtensionHash(v any) int {
	var buf bytes.Buffer

	if m, ok := v.(map[string]any); ok {
		fmt.Fprintf(&buf, "%s-", m["name"].(string))
		fmt.Fprintf(&buf, "%s-", m["publisher"].(string))
		fmt.Fprintf(&buf, "%s-", m["type"].(string))
		fmt.Fprintf(&buf, "%s-", m["type_handler_version"].(string))
		fmt.Fprintf(&buf, "%t-", m["auto_upgrade_minor_version"].(bool))

		if v, ok = m["force_update_tag"]; ok {
			fmt.Fprintf(&buf, "%s-", v)
		}

		if v, ok := m["provision_after_extensions"]; ok {
			fmt.Fprintf(&buf, "%s-", v)
		}

		// we need to ensure the whitespace is consistent
		settings := m["settings"].(string)
		if settings != "" {
			expandedSettings, err := pluginsdk.ExpandJsonFromString(settings)
			if err == nil {
				serializedSettings, err := pluginsdk.FlattenJsonToString(expandedSettings)
				if err == nil {
					fmt.Fprintf(&buf, "%s-", serializedSettings)
				}
			}
		}

		if v, ok := m["protected_settings"]; ok {
			settings := v.(string)
			if settings != "" {
				expandedSettings, err := pluginsdk.ExpandJsonFromString(settings)
				if err == nil {
					serializedSettings, err := pluginsdk.FlattenJsonToString(expandedSettings)
					if err == nil {
						fmt.Fprintf(&buf, "%s-", serializedSettings)
					}
				}
			}
		}

		if v, ok := m["protected_settings_from_key_vault"]; ok {
			protectedSettingsFromKeyVault := v.([]any)
			if len(protectedSettingsFromKeyVault) > 0 {
				fmt.Fprintf(&buf, "%s-", protectedSettingsFromKeyVault[0].(map[string]any)["secret_url"].(string))
				fmt.Fprintf(&buf, "%s-", protectedSettingsFromKeyVault[0].(map[string]any)["source_vault_id"].(string))
			}
		}
	}

	return pluginsdk.HashString(buf.String())
}

func ExpandVirtualMachineScaleSetExtensions(input []any) (extensionProfile *virtualmachinescalesets.VirtualMachineScaleSetExtensionProfile, hasHealthExtension bool, err error) {
	extensionProfile = &virtualmachinescalesets.VirtualMachineScaleSetExtensionProfile{}
	if len(input) == 0 {
		return extensionProfile, false, nil
	}

	extensions := make([]virtualmachinescalesets.VirtualMachineScaleSetExtension, 0)
	for _, v := range input {
		extensionRaw := v.(map[string]any)
		extension := virtualmachinescalesets.VirtualMachineScaleSetExtension{
			Name: pointer.To(extensionRaw["name"].(string)),
		}
		extensionType := extensionRaw["type"].(string)

		extensionProps := virtualmachinescalesets.VirtualMachineScaleSetExtensionProperties{
			Publisher:                pointer.To(extensionRaw["publisher"].(string)),
			Type:                     &extensionType,
			TypeHandlerVersion:       pointer.To(extensionRaw["type_handler_version"].(string)),
			AutoUpgradeMinorVersion:  pointer.To(extensionRaw["auto_upgrade_minor_version"].(bool)),
			EnableAutomaticUpgrade:   pointer.To(extensionRaw["automatic_upgrade_enabled"].(bool)),
			ProvisionAfterExtensions: pluginsdk.ExpandStringSlice(extensionRaw["provision_after_extensions"].([]any)),
		}

		if extensionType == "ApplicationHealthLinux" || extensionType == "ApplicationHealthWindows" {
			hasHealthExtension = true
		}

		if forceUpdateTag := extensionRaw["force_update_tag"]; forceUpdateTag != nil {
			extensionProps.ForceUpdateTag = pointer.To(forceUpdateTag.(string))
		}

		if val, ok := extensionRaw["settings"]; ok && val.(string) != "" {
			var result any
			if err := json.Unmarshal([]byte(val.(string)), &result); err != nil {
				return nil, false, fmt.Errorf("unmarshaling `settings`: %+v", err)
			}
			extensionProps.Settings = pointer.To(result)
		}

		protectedSettingsFromKeyVault := ExpandProtectedSettingsFromKeyVaultVMSS(extensionRaw["protected_settings_from_key_vault"].([]any))
		extensionProps.ProtectedSettingsFromKeyVault = protectedSettingsFromKeyVault

		if val, ok := extensionRaw["protected_settings"]; ok && val.(string) != "" {
			if protectedSettingsFromKeyVault != nil {
				return nil, false, errors.New("`protected_settings_from_key_vault` cannot be used with `protected_settings`")
			}

			var result any
			if err := json.Unmarshal([]byte(val.(string)), &result); err != nil {
				return nil, false, fmt.Errorf("unmarshaling `protected_settings`: %+v", err)
			}
			extensionProps.ProtectedSettings = pointer.To(result)
		}

		extension.Properties = &extensionProps
		extensions = append(extensions, extension)
	}
	extensionProfile.Extensions = &extensions

	return extensionProfile, hasHealthExtension, nil
}

func FlattenVirtualMachineScaleSetExtensions(input *virtualmachinescalesets.VirtualMachineScaleSetExtensionProfile, d *pluginsdk.ResourceData) ([]map[string]any, error) {
	result := make([]map[string]any, 0)
	if input == nil || input.Extensions == nil {
		return result, nil
	}

	// extensionsFromState holds the "extension" block, which is used to retrieve the "protected_settings" to fill it back the state,
	// since it is not returned from the API.
	extensionsFromState := map[string]map[string]any{}
	if extSet, ok := d.GetOk("extension"); ok && extSet != nil {
		extensions := extSet.(*pluginsdk.Set).List()
		for _, ext := range extensions {
			if ext == nil {
				continue
			}
			ext := ext.(map[string]any)
			extensionsFromState[ext["name"].(string)] = ext
		}
	}

	for _, v := range *input.Extensions {
		name := pointer.From(v.Name)

		autoUpgradeMinorVersion := false
		enableAutomaticUpgrade := false
		forceUpdateTag := ""
		provisionAfterExtension := make([]any, 0)
		protectedSettings := ""
		var protectedSettingsFromKeyVault *virtualmachinescalesets.KeyVaultSecretReference
		extPublisher := ""
		extSettings := ""
		extType := ""
		extTypeVersion := ""

		if props := v.Properties; props != nil {
			if props.Publisher != nil {
				extPublisher = *props.Publisher
			}

			if props.Type != nil {
				extType = *props.Type
			}

			if props.TypeHandlerVersion != nil {
				extTypeVersion = *props.TypeHandlerVersion
			}

			if props.AutoUpgradeMinorVersion != nil {
				autoUpgradeMinorVersion = *props.AutoUpgradeMinorVersion
			}

			if props.EnableAutomaticUpgrade != nil {
				enableAutomaticUpgrade = *props.EnableAutomaticUpgrade
			}

			if props.ForceUpdateTag != nil {
				forceUpdateTag = *props.ForceUpdateTag
			}

			if props.ProvisionAfterExtensions != nil {
				provisionAfterExtension = pluginsdk.FlattenSlice(props.ProvisionAfterExtensions)
			}

			if props.Settings != nil {
				extSettingsRaw, err := json.Marshal(props.Settings)
				if err != nil {
					return nil, fmt.Errorf("marshaling `settings`: %+v", err)
				}
				extSettings = string(extSettingsRaw)
			}

			protectedSettingsFromKeyVault = props.ProtectedSettingsFromKeyVault
		}
		// protected_settings isn't returned, so we attempt to get it from state otherwise set to empty string
		if ext, ok := extensionsFromState[name]; ok {
			if protectedSettingsFromState, ok := ext["protected_settings"]; ok {
				if protectedSettingsFromState.(string) != "" && protectedSettingsFromState.(string) != "{}" {
					protectedSettings = protectedSettingsFromState.(string)
				}
			}
		}

		result = append(result, map[string]any{
			"name":                              name,
			"auto_upgrade_minor_version":        autoUpgradeMinorVersion,
			"automatic_upgrade_enabled":         enableAutomaticUpgrade,
			"force_update_tag":                  forceUpdateTag,
			"provision_after_extensions":        provisionAfterExtension,
			"protected_settings":                protectedSettings,
			"protected_settings_from_key_vault": FlattenProtectedSettingsFromKeyVaultVMSS(protectedSettingsFromKeyVault),
			"publisher":                         extPublisher,
			"settings":                          extSettings,
			"type":                              extType,
			"type_handler_version":              extTypeVersion,
		})
	}
	return result, nil
}

func FlattenOrchestratedVirtualMachineScaleSetIdentity(input *identity.SystemAndUserAssignedMap) (*[]any, error) {
	var transform *identity.UserAssignedMap

	if input != nil {
		transform = &identity.UserAssignedMap{
			Type:        input.Type,
			IdentityIds: make(map[string]identity.UserAssignedIdentityDetails),
		}
		for k, v := range input.IdentityIds {
			transform.IdentityIds[k] = identity.UserAssignedIdentityDetails{
				ClientId:    v.ClientId,
				PrincipalId: v.PrincipalId,
			}
		}
	}

	return identity.FlattenUserAssignedMap(transform)
}

func ExpandVirtualMachineScaleSetSecurityProfile(input []any, securityEncryptionType string) (*virtualmachinescalesets.SecurityProfile, error) {
	encryptionType := virtualmachinescalesets.SecurityEncryptionTypes(securityEncryptionType)

	if len(input) == 0 || input[0] == nil {
		if encryptionType != "" {
			return nil, fmt.Errorf("`security_profile` must be specified when `os_disk.0.security_encryption_type` is set")
		}
		return nil, nil
	}

	item := input[0].(map[string]any)
	encryptionAtHost := item["host_encryption_enabled"].(bool)
	securityType := item["security_type"].(string)
	secureBoot := item["secure_boot_enabled"].(bool)
	vtpm := item["vtpm_enabled"].(bool)

	if encryptionType != "" {
		if encryptionType == virtualmachinescalesets.SecurityEncryptionTypesDiskWithVMGuestState && !secureBoot {
			return nil, fmt.Errorf("`security_profile.0.secure_boot_enabled` must be set to `true` when `os_disk.0.security_encryption_type` is set to `DiskWithVMGuestState`")
		}
		if !vtpm {
			return nil, fmt.Errorf("`security_profile.0.vtpm_enabled` must be set to `true` when `os_disk.0.security_encryption_type` is set")
		}
		if securityType != string(virtualmachinescalesets.SecurityTypesConfidentialVM) {
			return nil, fmt.Errorf("`security_profile.0.security_type` must be set to `%s` when `os_disk.0.security_encryption_type` is set", virtualmachinescalesets.SecurityTypesConfidentialVM)
		}
	} else if (secureBoot || vtpm) && securityType == "" {
		return nil, fmt.Errorf("`security_profile.0.security_type` must be set to `%s` or `%s` when `security_profile.0.secure_boot_enabled` or `security_profile.0.vtpm_enabled` is set to `true`", virtualmachinescalesets.SecurityTypesTrustedLaunch, virtualmachinescalesets.SecurityTypesConfidentialVM)
	}

	profile := &virtualmachinescalesets.SecurityProfile{
		EncryptionAtHost: pointer.To(encryptionAtHost),
	}
	if securityType != "" {
		profile.SecurityType = pointer.To(virtualmachinescalesets.SecurityTypes(securityType))
	}
	if secureBoot || vtpm {
		profile.UefiSettings = &virtualmachinescalesets.UefiSettings{
			SecureBootEnabled: pointer.To(secureBoot),
			VTpmEnabled:       pointer.To(vtpm),
		}
	}
	return profile, nil
}

func FlattenVirtualMachineScaleSetSecurityProfile(profile *virtualmachinescalesets.SecurityProfile, d *pluginsdk.ResourceData) []any {
	if profile == nil || (!d.GetRawConfig().IsNull() && pluginsdk.IsExplicitlyNullInConfig(d, "security_profile")) {
		return []any{}
	}

	securityProfile := map[string]any{
		"host_encryption_enabled": pointer.From(profile.EncryptionAtHost),
	}
	if profile.SecurityType != nil {
		securityProfile["security_type"] = string(*profile.SecurityType)
	}

	if profile.UefiSettings != nil {
		securityProfile["secure_boot_enabled"] = pointer.From(profile.UefiSettings.SecureBootEnabled)
		securityProfile["vtpm_enabled"] = pointer.From(profile.UefiSettings.VTpmEnabled)
	}

	return []any{securityProfile}
}
