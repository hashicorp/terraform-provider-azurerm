// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package virtual_machine

import (
	"strings"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2024-03-01/virtualmachines"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/compute/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/legacy/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/suppress"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func virtualMachineSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "Specifies the name of the Virtual Machine.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
		},

		"location": commonschema.Location(),

		"resource_group_name": commonschema.ResourceGroupName(),

		"zones": {
			Description: "A list of a single item of the Availability Zone which the Virtual Machine should be allocated in.",
			// @tombuildsstuff: since this is the legacy VM resource this is intentionally not using commonschema for consistency
			Type:     pluginsdk.TypeList,
			Optional: true,
			ForceNew: true,
			MaxItems: 1,
			Elem: &pluginsdk.Schema{
				Type:         pluginsdk.TypeString,
				ValidateFunc: validation.StringIsNotEmpty,
			},
		},

		"plan": {
			Type:     pluginsdk.TypeList,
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

		"availability_set_id": {
			Description: "The ID of the Availability Set in which the Virtual Machine should exist.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Computed:    true, // azignore:AZS007 - pre-existing violation
			ForceNew:    true,
			StateFunc: func(id any) string {
				return strings.ToLower(id.(string))
			},
			ConflictsWith: []string{"zones"},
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

		"identity": commonschema.SystemAssignedUserAssignedIdentityOptional(),

		"license_type": {
			Description: "Specifies the BYOL Type for this Virtual Machine. This is only applicable to Windows Virtual Machines.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Computed:    true, // azignore:AZS007 - pre-existing violation
			ValidateFunc: validation.StringInSlice([]string{
				"Windows_Client",
				"Windows_Server",
			}, false),
		},

		"vm_size": {
			Description:      "Specifies the [size of the Virtual Machine](https://docs.microsoft.com/azure/virtual-machines/sizes-general). See also [Azure VM Naming Conventions](https://docs.microsoft.com/azure/virtual-machines/vm-naming-conventions).",
			Type:             pluginsdk.TypeString,
			Required:         true,
			DiffSuppressFunc: suppress.CaseDifference,
		},

		// lintignore:S018
		"storage_image_reference": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			Computed: true, // azignore:AZS007 - pre-existing violation
			ForceNew: true,
			MaxItems: 1,
			Set:      resourceVirtualMachineStorageImageReferenceHash,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"id": {
						Description: "Specifies the ID of the Custom Image which the Virtual Machine should be created from.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						ForceNew:    true,
					},

					"publisher": {
						Description: "Specifies the publisher of the image used to create the virtual machine.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						ForceNew:    true,
					},

					"offer": {
						Description: "Specifies the offer of the image used to create the virtual machine.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						ForceNew:    true,
					},

					"sku": {
						Description: "Specifies the SKU of the image used to create the virtual machine.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						ForceNew:    true,
					},

					"version": {
						Description: "Specifies the version of the image used to create the virtual machine.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						// Note: O+C because Azure assigns a version when not explicitly set
						Computed: true,
						ForceNew: true,
					},
				},
			},
		},

		"storage_os_disk": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"os_type": {
						Description:  "Specifies the Operating System on the OS Disk.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Computed:     true, // azignore:AZS007 - pre-existing violation
						ValidateFunc: validation.StringInSlice(virtualmachines.PossibleValuesForOperatingSystemTypes(), false),
					},

					"name": {
						Description: "Specifies the name of the OS Disk.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"vhd_uri": {
						Description: "Specifies the URI of the VHD file backing this Unmanaged OS Disk.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						ForceNew:    true,
						ConflictsWith: []string{
							"storage_os_disk.0.managed_disk_id",
							"storage_os_disk.0.managed_disk_type",
						},
					},

					"managed_disk_id": {
						Description:   "Specifies the ID of an existing Managed Disk which should be attached as the OS Disk of this Virtual Machine. If this is set then the `create_option` must be set to `Attach`.",
						Type:          pluginsdk.TypeString,
						Optional:      true,
						Computed:      true, // azignore:AZS007 - pre-existing violation
						ForceNew:      true,
						ConflictsWith: []string{"storage_os_disk.0.vhd_uri"},
					},

					"managed_disk_type": {
						Description: "Specifies the type of Managed Disk which should be created.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						Computed:    true, // azignore:AZS007 - pre-existing violation
						ValidateFunc: validation.StringInSlice([]string{
							string(virtualmachines.StorageAccountTypesPremiumLRS),
							string(virtualmachines.StorageAccountTypesStandardLRS),
							string(virtualmachines.StorageAccountTypesStandardSSDLRS),
						}, false),
						ConflictsWith: []string{"storage_os_disk.0.vhd_uri"},
					},

					"image_uri": {
						Description: "Specifies the Image URI in the format `publisherName:offer:skus:version`. This field can also specify the [VHD URI](https://docs.microsoft.com/azure/virtual-machines/linux/tutorial-custom-images) of a custom VM image to clone. When cloning a Custom (Unmanaged) Disk Image the `os_type` field must be set.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"caching": {
						Description: "Specifies the caching requirements for the OS Disk.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						Computed:    true, // azignore:AZS007 - pre-existing violation
					},

					"create_option": {
						Description:      "Specifies how the OS Disk should be created.",
						Type:             pluginsdk.TypeString,
						Required:         true,
						DiffSuppressFunc: suppress.CaseDifference,
					},

					"disk_size_gb": {
						Description: "Specifies the size of the OS Disk in gigabytes.",
						Type:        pluginsdk.TypeInt,
						Optional:    true,
						// Note: O+C because Azure computes disk size when not specified
						Computed:     true,
						ValidateFunc: validation.IntBetween(0, 32767),
					},

					"write_accelerator_enabled": {
						Description: "Specifies if Write Accelerator is enabled on the disk. This can only be enabled on `Premium_LRS` managed disks with no caching and [M-Series VMs](https://docs.microsoft.com/azure/virtual-machines/workloads/sap/how-to-enable-write-accelerator).",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},
				},
			},
		},

		"delete_os_disk_on_termination": {
			Description: "Should the OS Disk (either the Managed Disk / VHD Blob) be deleted when the Virtual Machine is destroyed?",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"storage_data_disk": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Computed: true, // azignore:AZS007 - pre-existing violation
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "The name of the Data Disk.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"vhd_uri": {
						Description: "Specifies the URI of the VHD file backing this Unmanaged Data Disk.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"managed_disk_id": {
						Description:      "Specifies the ID of an Existing Managed Disk which should be attached to this Virtual Machine. When this field is set `create_option` must be set to `Attach`.",
						Type:             pluginsdk.TypeString,
						Optional:         true,
						Computed:         true, // azignore:AZS007 - pre-existing violation
						DiffSuppressFunc: suppress.CaseDifference,
					},

					"managed_disk_type": {
						Description: "Specifies the type of managed disk to create.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						Computed:    true, // azignore:AZS007 - pre-existing violation
						ValidateFunc: validation.StringInSlice([]string{
							string(virtualmachines.StorageAccountTypesPremiumLRS),
							string(virtualmachines.StorageAccountTypesStandardLRS),
							string(virtualmachines.StorageAccountTypesStandardSSDLRS),
							string(virtualmachines.StorageAccountTypesUltraSSDLRS),
						}, false),
					},

					"create_option": {
						Description:      "Specifies how the data disk should be created.",
						Type:             pluginsdk.TypeString,
						Required:         true,
						DiffSuppressFunc: suppress.CaseDifference,
					},

					"caching": {
						Description: "Specifies the caching requirements for the Data Disk.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						Computed:    true, // azignore:AZS007 - pre-existing violation
					},

					"disk_size_gb": {
						Description: "Specifies the size of the data disk in gigabytes.",
						Type:        pluginsdk.TypeInt,
						Optional:    true,
						// Note: O+C because Azure computes disk size when not specified
						Computed:     true,
						ValidateFunc: validation.IntBetween(0, 32767),
					},

					"lun": {
						Description: "Specifies the logical unit number of the data disk. This needs to be unique within all the Data Disks on the Virtual Machine.",
						Type:        pluginsdk.TypeInt,
						Required:    true,
					},

					"write_accelerator_enabled": {
						Description: "Specifies if Write Accelerator is enabled on the disk. This can only be enabled on `Premium_LRS` managed disks with no caching and [M-Series VMs](https://docs.microsoft.com/azure/virtual-machines/workloads/sap/how-to-enable-write-accelerator).",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},
				},
			},
		},

		"delete_data_disks_on_termination": {
			Description: "Should the Data Disks (either the Managed Disks / VHD Blobs) be deleted when the Virtual Machine is destroyed?",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"boot_diagnostics": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"enabled": {
						Description: "Should Boot Diagnostics be enabled for this Virtual Machine?",
						Type:        pluginsdk.TypeBool,
						Required:    true,
					},

					"storage_uri": {
						Description: "The Storage Account's Blob Endpoint which should hold the virtual machine's diagnostic files.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},
				},
			},
		},

		"additional_capabilities": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"ultra_ssd_enabled": {
						Description: "Should Ultra SSD disk be enabled for this Virtual Machine?",
						Type:        pluginsdk.TypeBool,
						Required:    true,
						ForceNew:    true,
					},
				},
			},
		},

		// lintignore:S018
		"os_profile": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			MaxItems: 1,
			Set:      resourceVirtualMachineStorageOsProfileHash,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"computer_name": {
						Description: "Specifies the name of the Virtual Machine.",
						Type:        pluginsdk.TypeString,
						Required:    true,
						ForceNew:    true,
					},

					"admin_username": {
						Description: "Specifies the name of the local administrator account.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"admin_password": {
						Description: "(Optional for Windows, Optional for Linux) The password associated with the local administrator account.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						Sensitive:   true,
					},

					"custom_data": {
						Description: "Specifies custom data to supply to the machine. On Linux-based systems, this can be used as a cloud-init script. On other systems, this will be copied as a file on disk. Internally, Terraform will base64 encode this value before sending it to the API. The maximum length of the binary array is 65535 bytes.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						Computed:    true, // azignore:AZS007 - pre-existing violation
						ForceNew:    true,
						StateFunc:   helpers.UserDataStateFunc,
					},
				},
			},
		},

		// lintignore:S018
		"os_profile_windows_config": {
			Type:          pluginsdk.TypeSet,
			Optional:      true,
			MaxItems:      1,
			Set:           resourceVirtualMachineStorageOsProfileWindowsConfigHash,
			ConflictsWith: []string{"os_profile_linux_config"},
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"provision_vm_agent": {
						Description: "Should the Azure Virtual Machine Guest Agent be installed on this Virtual Machine?",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},
					"enable_automatic_upgrades": {
						Description: "Are automatic updates enabled on this Virtual Machine?",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},
					"timezone": {
						Description:      "Specifies the time zone of the virtual machine, [the.",
						Type:             pluginsdk.TypeString,
						Optional:         true,
						ForceNew:         true,
						ValidateFunc:     validate.VirtualMachineTimeZoneCaseInsensitive(),
						DiffSuppressFunc: suppress.CaseDifference,
					},
					"winrm": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"protocol": {
									Description: "Specifies the protocol of listener.",
									Type:        pluginsdk.TypeString,
									Required:    true,
									ValidateFunc: validation.StringInSlice([]string{
										"HTTP",
										"HTTPS",
									}, false),
								},
								"certificate_url": {
									Description: "The ID of the Key Vault Secret which contains the encrypted Certificate which should be installed on the Virtual Machine. This certificate must also be specified in the `vault_certificates` block within the `os_profile_secrets` block.",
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
									ValidateFunc: validation.StringInSlice([]string{
										"oobeSystem",
									}, false),
								},
								"component": {
									Description: "Specifies the name of the component to configure with the added content. The only allowable value is `Microsoft-Windows-Shell-Setup`.",
									Type:        pluginsdk.TypeString,
									Required:    true,
									ValidateFunc: validation.StringInSlice([]string{
										"Microsoft-Windows-Shell-Setup",
									}, false),
								},
								"setting_name": {
									Description: "Specifies the name of the setting to which the content applies.",
									Type:        pluginsdk.TypeString,
									Required:    true,
									ValidateFunc: validation.StringInSlice([]string{
										"AutoLogon",
										"FirstLogonCommands",
									}, false),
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
			Type:          pluginsdk.TypeSet,
			Optional:      true,
			MaxItems:      1,
			Set:           resourceVirtualMachineStorageOsProfileLinuxConfigHash,
			ConflictsWith: []string{"os_profile_windows_config"},
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"disable_password_authentication": {
						Description: "Specifies whether password authentication should be disabled. If set to `false`, an `admin_password` must be specified.",
						Type:        pluginsdk.TypeBool,
						Required:    true,
					},
					"ssh_keys": {
						Description: "This field is required if `disable_password_authentication` is set to `true`.",
						Type:        pluginsdk.TypeList,
						Optional:    true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"path": {
									Description: "The path of the destination file on the virtual machine",
									Type:        pluginsdk.TypeString,
									Required:    true,
								},
								"key_data": {
									Type:     pluginsdk.TypeString,
									Required: true,
								},
							},
						},
					},
				},
			},
		},

		"os_profile_secrets": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"source_vault_id": {
						Description: "Specifies the ID of the Key Vault to use.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"vault_certificates": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"certificate_url": {
									Description: "The ID of the Key Vault Secret. Stored secret is the Base64 encoding of a JSON Object that which is encoded in UTF-8 of which the contents need to be:",
									Type:        pluginsdk.TypeString,
									Required:    true,
								},
								"certificate_store": {
									Description: "(Required, on windows machines) Specifies the certificate store on the Virtual Machine where the certificate should be added to, such as `My`.",
									Type:        pluginsdk.TypeString,
									Optional:    true,
								},
							},
						},
					},
				},
			},
		},

		"network_interface_ids": {
			Description: "A list of Network Interface IDs which should be associated with the Virtual Machine.",
			Type:        pluginsdk.TypeList,
			Required:    true,
			Elem: &pluginsdk.Schema{
				Type:         pluginsdk.TypeString,
				ValidateFunc: validation.StringIsNotEmpty,
			},
		},

		"primary_network_interface_id": {
			Description: "The ID of the Network Interface (which must be attached to the Virtual Machine) which should be the Primary Network Interface for this Virtual Machine.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
		},

		"tags": commonschema.Tags(),
	}
}
