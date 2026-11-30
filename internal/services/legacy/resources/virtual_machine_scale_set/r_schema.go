// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package virtual_machine_scale_set

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2025-04-01/virtualmachinescalesets"
	"github.com/hashicorp/terraform-provider-azurerm/helpers/azure"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/legacy/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/suppress"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func virtualMachineScaleSetSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "Specifies the name of the virtual machine scale set resource.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"location": commonschema.Location(),

		"resource_group_name": commonschema.ResourceGroupName(),

		"zones": {
			Description: "A list of availability zones to spread the Virtual Machines over.",
			// @tombuildsstuff: since this is the legacy VMSS resource this is intentionally not using commonschema for consistency
			Type:     pluginsdk.TypeList,
			Optional: true,
			ForceNew: true,
			Elem: &pluginsdk.Schema{
				Type:         pluginsdk.TypeString,
				ValidateFunc: validation.StringIsNotEmpty,
			},
		},

		"identity": commonschema.SystemAssignedUserAssignedIdentityOptional(),

		"sku": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description:  "Specifies the size of virtual machines in a scale set.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"tier": {
						Description:      "Specifies the tier of virtual machines in a scale set.",
						Type:             pluginsdk.TypeString,
						Optional:         true,
						Computed:         true, // azignore:AZS007 - pre-existing violation
						DiffSuppressFunc: suppress.CaseDifference,
					},

					"capacity": {
						Description:  "Specifies the number of virtual machines in the scale set.",
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IntAtLeast(0),
					},
				},
			},
		},

		"license_type": {
			Description: "(Optional, when a Windows machine) Specifies the Windows OS license type. If supplied, the only.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Computed:    true, // azignore:AZS007 - pre-existing violation
			ValidateFunc: validation.StringInSlice([]string{
				"Windows_Client",
				"Windows_Server",
			}, false),
		},

		"upgrade_policy_mode": {
			Description:  "Specifies the mode of an upgrade to virtual machines in the scale set. When choosing `Rolling`, you will need to set a health probe.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringInSlice(virtualmachinescalesets.PossibleValuesForUpgradeMode(), false),
		},

		"health_probe_id": {
			Description:  "Specifies the identifier for the load balancer health probe.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: azure.ValidateResourceID,
		},

		"automatic_os_upgrade": {
			Description: "Automatic OS patches can be applied by Azure to your scaleset. This is particularly useful when `upgrade_policy_mode` is set to `Rolling`.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"rolling_upgrade_policy": {
			Description:      "This is only applicable when the `upgrade_policy_mode` is `Rolling`.",
			Type:             pluginsdk.TypeList,
			Optional:         true,
			MaxItems:         1,
			DiffSuppressFunc: azureRmVirtualMachineScaleSetSuppressRollingUpgradePolicyDiff,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"max_batch_instance_percent": {
						Description:  "The maximum percent of total virtual machine instances that will be upgraded simultaneously by the rolling upgrade in one batch. As this is a maximum, unhealthy instances in previous or future batches can cause the percentage of instances in a batch to decrease to ensure higher reliability.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      20,
						ValidateFunc: validation.IntBetween(5, 100),
					},

					"max_unhealthy_instance_percent": {
						Description:  "The maximum percentage of the total virtual machine instances in the scale set that can be simultaneously unhealthy, either as a result of being upgraded, or by being found in an unhealthy state by the virtual machine health checks before the rolling upgrade aborts. This constraint will be checked prior to starting any batch.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      20,
						ValidateFunc: validation.IntBetween(5, 100),
					},

					"max_unhealthy_upgraded_instance_percent": {
						Description:  "The maximum percentage of upgraded virtual machine instances that can be found to be in an unhealthy state. This check will happen after each batch is upgraded. If this percentage is ever exceeded, the rolling update aborts.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      20,
						ValidateFunc: validation.IntBetween(5, 100),
					},

					"pause_time_between_batches": {
						Description:  "The wait time between completing the update for all virtual machines in one batch and starting the next batch. The time duration should be specified in ISO 8601 format for duration (<https://en.wikipedia.org/wiki/ISO_8601#Durations>).",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      "PT0S",
						ValidateFunc: validation.ISO8601Duration,
					},
				},
			},
		},

		"overprovision": {
			Description: "Specifies whether the virtual machine scale set should be overprovisioned.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     true,
		},

		"single_placement_group": {
			Description: "Specifies whether the scale set is limited to a single placement group with a maximum size of 100 virtual machines. If set to false, managed disks must be used. See [documentation](https://docs.microsoft.com/azure/virtual-machine-scale-sets/virtual-machine-scale-sets-placement-groups) for more information.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
			Default:     true,
		},

		"priority": {
			Description: "Specifies the priority for the Virtual Machines in the Scale Set.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringInSlice([]string{
				string(virtualmachinescalesets.VirtualMachinePriorityTypesLow),
				string(virtualmachinescalesets.VirtualMachinePriorityTypesRegular),
			}, false),
		},

		"eviction_policy": {
			Description:  "Specifies the eviction policy for Virtual Machines in this Scale Set.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringInSlice(virtualmachinescalesets.PossibleValuesForVirtualMachineEvictionPolicyTypes(), false),
		},

		"os_profile": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"computer_name_prefix": {
						Description: "Specifies the computer name prefix for all of the virtual machines in the scale set. Computer name prefixes must be 1 to 9 characters long for windows images and 1 - 58 for Linux.",
						Type:        pluginsdk.TypeString,
						Required:    true,
						ForceNew:    true,
					},

					"admin_username": {
						Description:  "Specifies the administrator account name to use for all the instances of virtual machines in the scale set.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"admin_password": {
						Description:  "Specifies the administrator password to use for all the instances of virtual machines in a scale set.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Sensitive:    true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"custom_data": {
						Description:      "Specifies custom data to supply to the machine. On Linux-based systems, this can be used as a cloud-init script. On other systems, this will be copied as a file on disk. Internally, Terraform will base64 encode this value before sending it to the API. The maximum length of the binary array is 65535 bytes.",
						Type:             pluginsdk.TypeString,
						Optional:         true,
						StateFunc:        helpers.UserDataStateFunc,
						DiffSuppressFunc: userDataDiffSuppressFunc,
					},
				},
			},
		},

		"os_profile_secrets": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"source_vault_id": {
						Description:  "Specifies the key vault to use.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: azure.ValidateResourceID,
					},

					"vault_certificates": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"certificate_url": {
									Description: "It is the Base64 encoding of a JSON Object that which is encoded in UTF-8 of which the contents need to be `data`, `dataType` and `password`.",
									Type:        pluginsdk.TypeString,
									Required:    true,
								},
								"certificate_store": {
									Description: "(Required, on windows machines) Specifies the certificate store on the Virtual Machine where the certificate should be added to.",
									Type:        pluginsdk.TypeString,
									Optional:    true,
								},
							},
						},
					},
				},
			},
		},

		// lintignore:S018
		"os_profile_windows_config": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			MaxItems: 1,
			Set:      resourceVirtualMachineScaleSetOsProfileWindowsConfigHash,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"provision_vm_agent": {
						Description: "Indicates whether virtual machine agent should be provisioned on the virtual machines in the scale set.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
					},
					"enable_automatic_upgrades": {
						Description: "Indicates whether virtual machines in the scale set are enabled for automatic updates.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
					},
					"winrm": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"protocol": {
									Description: "Specifies the protocol of listener",
									Type:        pluginsdk.TypeString,
									Required:    true,
								},
								"certificate_url": {
									Description: "Specifies URL of the certificate with which new Virtual Machines is provisioned.",
									Type:        pluginsdk.TypeString,
									Optional:    true,
								},
							},
						},
					},
					"additional_unattend_config": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"pass": {
									Description: "Specifies the name of the pass that the content applies to. The only allowable value is `oobeSystem`.",
									Type:        pluginsdk.TypeString,
									Required:    true,
								},
								"component": {
									Description: "Specifies the name of the component to configure with the added content. The only allowable value is `Microsoft-Windows-Shell-Setup`.",
									Type:        pluginsdk.TypeString,
									Required:    true,
								},
								"setting_name": {
									Description: "Specifies the name of the setting to which the content applies.",
									Type:        pluginsdk.TypeString,
									Required:    true,
								},
								"content": {
									Description: "Specifies the base-64 encoded XML formatted content that is added to the unattend.xml file for the specified path and component.",
									Type:        pluginsdk.TypeString,
									Required:    true,
									Sensitive:   true,
								},
							},
						},
					},
				},
			},
		},

		// lintignore:S018
		"os_profile_linux_config": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			Computed: true, // azignore:AZS007 - pre-existing violation
			MaxItems: 1,
			Set:      resourceVirtualMachineScaleSetOsProfileLinuxConfigHash,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"disable_password_authentication": {
						Description: "Specifies whether password authentication should be disabled.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						ForceNew:    true,
						Default:     false,
					},
					"ssh_keys": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"path": {
									Description: "The path of the destination file on the virtual machine",
									Type:        pluginsdk.TypeString,
									Required:    true,
								},
								"key_data": {
									Type:     pluginsdk.TypeString,
									Optional: true,
								},
							},
						},
					},
				},
			},
		},

		// lintignore:S018
		"network_profile": {
			Type:     pluginsdk.TypeSet,
			Required: true,
			Set:      resourceVirtualMachineScaleSetNetworkConfigurationHash,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description:  "Specifies the name of the network interface configuration.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"primary": {
						Description: "Indicates whether network interfaces created from the network interface configuration will be the primary NIC of the VM.",
						Type:        pluginsdk.TypeBool,
						Required:    true,
					},

					"accelerated_networking": {
						Description: "Specifies whether to enable accelerated networking or not.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
					},

					"ip_forwarding": {
						Description: "Whether IP forwarding is enabled on this NIC.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},

					"network_security_group_id": {
						Description:  "Specifies the identifier for the network security group.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: azure.ValidateResourceID,
					},

					"dns_settings": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"dns_servers": {
									Description: "Specifies an array of DNS servers.",
									Type:        pluginsdk.TypeList,
									Required:    true,
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeString,
										ValidateFunc: validation.StringIsNotEmpty,
									},
								},
							},
						},
					},

					"ip_configuration": {
						Type:     pluginsdk.TypeList,
						Required: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"name": {
									Description:  "Specifies name of the IP configuration.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},

								"subnet_id": {
									Description:  "Specifies the identifier of the subnet.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: azure.ValidateResourceID,
								},

								"application_gateway_backend_address_pool_ids": {
									Description: "Specifies an array of references to backend address pools of application gateways. A scale set can reference backend address pools of multiple application gateways. Multiple scale sets can use the same application gateway.",
									Type:        pluginsdk.TypeSet,
									Optional:    true,
									Set:         pluginsdk.HashString,
									Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
								},

								"application_security_group_ids": {
									Description: "Specifies up to `20` application security group IDs.",
									Type:        pluginsdk.TypeSet,
									Optional:    true,
									MaxItems:    20,
									Set:         pluginsdk.HashString,
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeString,
										ValidateFunc: azure.ValidateResourceID,
									},
								},

								"load_balancer_backend_address_pool_ids": {
									Description: "Specifies an array of references to backend address pools of load balancers. A scale set can reference backend address pools of one public and one internal load balancer. Multiple scale sets cannot use the same load balancer.",
									Type:        pluginsdk.TypeSet,
									Optional:    true,
									Set:         pluginsdk.HashString,
									Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
								},

								"load_balancer_inbound_nat_rules_ids": {
									Description: "Specifies an array of references to inbound NAT pools for load balancers. A scale set can reference inbound NAT pools of one public and one internal load balancer. Multiple scale sets cannot use the same load balancer.",
									Type:        pluginsdk.TypeSet,
									Optional:    true,
									Computed:    true, // azignore:AZS007 - pre-existing violation
									Set:         pluginsdk.HashString,
									Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
								},

								"primary": {
									Description: "Specifies if this ip_configuration is the primary one.",
									Type:        pluginsdk.TypeBool,
									Required:    true,
								},

								"public_ip_address_configuration": {
									Description: "Describes a virtual machines scale set IP Configuration's PublicIPAddress configuration.",
									Type:        pluginsdk.TypeList,
									Optional:    true,
									MaxItems:    1,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"name": {
												Description: "The name of the public IP address configuration",
												Type:        pluginsdk.TypeString,
												Required:    true,
											},

											"idle_timeout": {
												Description:  "The idle timeout in minutes. This value must be between 4 and 30.",
												Type:         pluginsdk.TypeInt,
												Required:     true,
												ValidateFunc: validation.IntBetween(4, 32),
											},

											"domain_name_label": {
												Description: "The domain name label for the DNS settings.",
												Type:        pluginsdk.TypeString,
												Required:    true,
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

		"boot_diagnostics": {
			Description: "A `boot_diagnostics` block as referenced below.",
			Type:        pluginsdk.TypeList,
			Optional:    true,
			MaxItems:    1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"enabled": {
						Description: "Whether to enable boot diagnostics for the virtual machine.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     true,
					},

					"storage_uri": {
						Description: "Blob endpoint for the storage account to hold the virtual machine's diagnostic files. This must be the root of a storage account, and not a storage container.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},
				},
			},
		},

		// lintignore:S018
		"storage_profile_os_disk": {
			Type:     pluginsdk.TypeSet,
			Required: true,
			MaxItems: 1,
			Set:      resourceVirtualMachineScaleSetStorageProfileOsDiskHash,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "Specifies the disk name.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"image": {
						Description: "Specifies the blob URI for user image. A virtual machine scale set creates an os disk in the same container as the user image. Updating the osDisk image causes the existing disk to be deleted and a new one created with the new image. If the VM scale set is in Manual upgrade mode then the virtual machines are not updated until they have manualUpgrade applied to them. When setting this field `os_type` needs to be specified.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"vhd_containers": {
						Description: "Specifies the VHD URI.",
						Type:        pluginsdk.TypeSet,
						Optional:    true,
						Set:         pluginsdk.HashString,
						Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
					},

					"managed_disk_type": {
						Description: "Specifies the type of managed disk to create. Value you must be either `Standard_LRS`, `StandardSSD_LRS` or `Premium_LRS`.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						Computed:    true, // azignore:AZS007 - pre-existing violation
						ValidateFunc: validation.StringInSlice([]string{
							string(virtualmachinescalesets.StorageAccountTypesPremiumLRS),
							string(virtualmachinescalesets.StorageAccountTypesStandardLRS),
							string(virtualmachinescalesets.StorageAccountTypesStandardSSDLRS),
						}, false),
					},

					"caching": {
						Description: "Specifies the caching requirements.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						Computed:    true, // azignore:AZS007 - pre-existing violation
					},

					"os_type": {
						Description: "Specifies the operating system Type.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"create_option": {
						Description: "Specifies how the virtual machine should be created.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},
				},
			},
		},

		"storage_profile_data_disk": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"lun": {
						Description: "Specifies the Logical Unit Number of the disk in each virtual machine in the scale set.",
						Type:        pluginsdk.TypeInt,
						Required:    true,
					},

					"create_option": {
						Description: "Specifies how the data disk should be created.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"caching": {
						Description: "Specifies the caching requirements.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						Computed:    true, // azignore:AZS007 - pre-existing violation
					},

					"disk_size_gb": {
						Description: "Specifies the size of the disk in GB. This element is required when creating an empty disk.",
						Type:        pluginsdk.TypeInt,
						Optional:    true,
						// Note: O+C because Azure computes disk size when not specified
						Computed:     true,
						ValidateFunc: validation.IntBetween(0, 32767),
					},

					"managed_disk_type": {
						Description: "Specifies the type of managed disk to create.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						Computed:    true, // azignore:AZS007 - pre-existing violation
						ValidateFunc: validation.StringInSlice([]string{
							string(virtualmachinescalesets.StorageAccountTypesPremiumLRS),
							string(virtualmachinescalesets.StorageAccountTypesStandardLRS),
							string(virtualmachinescalesets.StorageAccountTypesStandardSSDLRS),
						}, false),
					},
				},
			},
		},

		// lintignore:S018
		"storage_profile_image_reference": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			Computed: true, // azignore:AZS007 - pre-existing violation
			MaxItems: 1,
			Set:      resourceVirtualMachineScaleSetStorageProfileImageReferenceHash,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"id": {
						Description: "Specifies the ID of the (custom) image to use to create the virtual machine scale set, as in the [example below](#example-of-storage_profile_image_reference-with-id).",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"publisher": {
						Description: "Specifies the publisher of the image used to create the virtual machines.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"offer": {
						Description: "Specifies the offer of the image used to create the virtual machines.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"sku": {
						Description: "Specifies the SKU of the image used to create the virtual machines.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"version": {
						Description: "Specifies the version of the image used to create the virtual machines.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},
				},
			},
		},

		// lintignore:S018
		"plan": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "Specifies the name of the image from the marketplace.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"publisher": {
						Description: "Specifies the publisher of the image.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"product": {
						Description: "Specifies the product of the image from the marketplace.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},
				},
			},
		},

		// lintignore:S018
		"extension": {
			Description: "Can be specified multiple times to add extension profiles to the scale set.",
			Type:        pluginsdk.TypeSet,
			Optional:    true,
			Set:         resourceVirtualMachineScaleSetExtensionHash,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "Specifies the name of the extension.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"publisher": {
						Description: "The publisher of the extension, available publishers can be found by using the Azure CLI.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"type": {
						Description: "The type of extension, available types for a publisher can be found using the Azure CLI.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"type_handler_version": {
						Description: "Specifies the version of the extension to use, available versions can be found using the Azure CLI.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"auto_upgrade_minor_version": {
						Description: "Specifies whether or not to use the latest minor version available.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
					},

					"provision_after_extensions": {
						Description: "Specifies a dependency array of extensions required to be executed before, the array stores the name of each extension.",
						Type:        pluginsdk.TypeSet,
						Optional:    true,
						Set:         pluginsdk.HashString,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validation.StringIsNotEmpty,
						},
					},

					"settings": {
						Description:      "The settings passed to the extension, these are specified as a JSON object in a string.",
						Type:             pluginsdk.TypeString,
						Optional:         true,
						ValidateFunc:     validation.StringIsJSON,
						DiffSuppressFunc: pluginsdk.SuppressJsonDiff,
					},

					"protected_settings": {
						Description:      "The protected_settings passed to the extension, like settings, these are specified as a JSON object in a string.",
						Type:             pluginsdk.TypeString,
						Optional:         true,
						Sensitive:        true,
						ValidateFunc:     validation.StringIsJSON,
						DiffSuppressFunc: pluginsdk.SuppressJsonDiff,
					},
				},
			},
		},

		"proximity_placement_group_id": {
			Description: "The ID of the Proximity Placement Group to which this Virtual Machine should be assigned.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			ForceNew:    true,

			// We have to ignore case due to incorrect capitalisation of resource group name in
			// proximity placement group ID in the response we get from the API request
			//
			// todo can be removed when https://github.com/Azure/azure-sdk-for-go/issues/5699 is fixed
			DiffSuppressFunc: suppress.CaseDifference,
		},

		"tags": commonschema.Tags(),
	}
}
