// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"context"
	"errors"
	"math"

	"fmt"
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2022-03-03/galleryapplicationversions"
	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2023-04-02/disks"
	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2024-03-01/virtualmachines"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/suppress"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func VirtualMachineAdditionalCapabilitiesSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				// TODO: confirm this command

				// NOTE: requires registration to use:
				// $ az feature show --namespace Microsoft.Compute --name UltraSSDWithVMSS
				// $ az provider register -n Microsoft.Compute
				"ultra_ssd_enabled": {
					Description: "Whether the capacity to enable Data Disks of the `UltraSSD_LRS` Storage Account type should be supported on this Virtual Machine.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},

				"hibernation_enabled": {
					Description: "Whether to enable the hibernation capability.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},
			},
		},
	}
}

func ExpandVirtualMachineAdditionalCapabilities(input []any) *virtualmachines.AdditionalCapabilities {
	capabilities := virtualmachines.AdditionalCapabilities{}

	if len(input) > 0 {
		raw := input[0].(map[string]any)

		capabilities.UltraSSDEnabled = pointer.To(raw["ultra_ssd_enabled"].(bool))

		capabilities.HibernationEnabled = pointer.To(raw["hibernation_enabled"].(bool))
	}

	return &capabilities
}

func FlattenVirtualMachineAdditionalCapabilities(input *virtualmachines.AdditionalCapabilities) []any {
	if input == nil {
		return []any{}
	}

	return []any{
		map[string]any{
			"ultra_ssd_enabled":   pointer.From(input.UltraSSDEnabled),
			"hibernation_enabled": pointer.From(input.HibernationEnabled),
		},
	}
}

func ExpandVirtualMachineNetworkInterfaceIDs(input []any) []virtualmachines.NetworkInterfaceReference {
	output := make([]virtualmachines.NetworkInterfaceReference, 0)

	for i, v := range input {
		output = append(output, virtualmachines.NetworkInterfaceReference{
			Id: pointer.To(v.(string)),
			Properties: &virtualmachines.NetworkInterfaceReferenceProperties{
				Primary: pointer.To(i == 0),
			},
		})
	}

	return output
}

func FlattenVirtualMachineNetworkInterfaceIDs(input *[]virtualmachines.NetworkInterfaceReference) []any {
	if input == nil {
		return []any{}
	}

	output := make([]any, 0)

	for _, v := range *input {
		if v.Id == nil {
			continue
		}

		output = append(output, *v.Id)
	}

	return output
}

func VirtualMachineOSDiskSchema() *pluginsdk.Schema {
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
					ValidateFunc: validation.StringInSlice(virtualmachines.PossibleValuesForCachingTypes(), false),
				},

				"storage_account_type": {
					Description: "The Type of Storage Account which should back the Internal OS Disk.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					Computed:    true, // azignore:AZS007 - pre-existing violation
					// whilst this appears in the Update block the API returns this when changing:
					// Changing property 'osDisk.managedDisk.storageAccountType' is not allowed
					ForceNew: true,
					ValidateFunc: validation.StringInSlice([]string{
						// note: OS Disks don't support Ultra SSDs or PremiumV2_LRS
						string(virtualmachines.StorageAccountTypesPremiumLRS),
						string(virtualmachines.StorageAccountTypesStandardLRS),
						string(virtualmachines.StorageAccountTypesStandardSSDLRS),
						string(virtualmachines.StorageAccountTypesStandardSSDZRS),
						string(virtualmachines.StorageAccountTypesPremiumZRS),
					}, false),
					DiffSuppressFunc: func(_, oldVal, newVal string, d *schema.ResourceData) bool {
						// When specifying an existing disk to use as the O/S disk, this value cannot be specified
						// so we must suppress the Diff/ForceNew
						existingDiskId, _ := pluginsdk.GoValueFromTerraformValue[string](d.GetRawConfig().AsValueMap()["os_managed_disk_id"])
						return pointer.From(existingDiskId) != ""
					},
					// ConflictsWith: []string{"os_managed_disk_id"},
					ExactlyOneOf: []string{
						"os_managed_disk_id",
						"os_disk.0.storage_account_type",
					},
				},

				// Optional
				"diff_disk_settings": {
					Type:     pluginsdk.TypeList,
					Optional: true,
					ForceNew: true,
					MaxItems: 1,
					ConflictsWith: []string{
						"os_managed_disk_id",
					},
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"option": {
								Description:  "The Ephemeral Disk Settings for the OS Disk.",
								Type:         pluginsdk.TypeString,
								Required:     true,
								ForceNew:     true,
								ValidateFunc: validation.StringInSlice(virtualmachines.PossibleValuesForDiffDiskOptions(), false),
							},
							"placement": {
								Description:  "Where to store the Ephemeral Disk.",
								Type:         pluginsdk.TypeString,
								Optional:     true,
								ForceNew:     true,
								Default:      string(virtualmachines.DiffDiskPlacementCacheDisk),
								ValidateFunc: validation.StringInSlice(virtualmachines.PossibleValuesForDiffDiskPlacement(), false),
							},
						},
					},
				},

				"disk_encryption_set_id": {
					Description:  "The ID of the Disk Encryption Set which should be used to Encrypt this OS Disk.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.AsGeneratedID(commonids.ParseDiskEncryptionSetIDInsensitively),
					// the Compute/VM API is broken and returns the Resource Group name in UPPERCASE
					DiffSuppressFunc: suppress.CaseDifference,
					ConflictsWith:    []string{"os_disk.0.secure_vm_disk_encryption_set_id"},
				},

				"disk_size_gb": {
					Description: "The Size of the Internal OS Disk in GB, if you wish to vary from the size used in the image this Virtual Machine is sourced from.",
					Type:        pluginsdk.TypeInt,
					Optional:    true,
					// Note: O+C because Azure computes disk size when not specified
					Computed:     true,
					ValidateFunc: validation.IntBetween(0, 4095),
				},

				"name": {
					Description: "The name which should be used for the Internal OS Disk.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					Computed:    true, // azignore:AZS007 - pre-existing violation
					ForceNew:    true,
					ConflictsWith: []string{
						"os_managed_disk_id",
					},
				},

				"secure_vm_disk_encryption_set_id": {
					Description:   "The ID of the Disk Encryption Set which should be used to Encrypt this OS Disk when the Virtual Machine is a Confidential VM.",
					Type:          pluginsdk.TypeString,
					Optional:      true,
					ForceNew:      true,
					ValidateFunc:  validation.AsGeneratedID(commonids.ParseDiskEncryptionSetIDInsensitively),
					ConflictsWith: []string{"os_disk.0.disk_encryption_set_id"},
				},

				"security_encryption_type": {
					Description: "Encryption Type when the Virtual Machine is a Confidential VM.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					ForceNew:    true,
					ValidateFunc: validation.StringInSlice([]string{
						string(virtualmachines.SecurityEncryptionTypesVMGuestStateOnly),
						string(virtualmachines.SecurityEncryptionTypesDiskWithVMGuestState),
					}, false),
				},

				"write_accelerator_enabled": {
					Description: "Whether Write Accelerator should be Enabled for this OS Disk.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},

				"id": {
					Description: "The ID of the OS disk.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
			},
		},
	}
}

func ExpandVirtualMachineOSDisk(input []any, osType virtualmachines.OperatingSystemTypes) (*virtualmachines.OSDisk, error) {
	raw := input[0].(map[string]any)
	caching := raw["caching"].(string)

	disk := virtualmachines.OSDisk{
		Caching: pointer.ToEnum[virtualmachines.CachingTypes](caching),
		ManagedDisk: &virtualmachines.ManagedDiskParameters{
			StorageAccountType: pointer.ToEnum[virtualmachines.StorageAccountTypes](raw["storage_account_type"].(string)),
		},
		WriteAcceleratorEnabled: pointer.To(raw["write_accelerator_enabled"].(bool)),

		// these have to be hard-coded so there's no point exposing them
		// for CreateOption, whilst it's possible for this to be "Attach" for an OS Disk
		// from what we can tell this approach has been superseded by provisioning from
		// an image of the machine (e.g. an Image/Shared Image Gallery)
		CreateOption: virtualmachines.DiskCreateOptionTypesFromImage,
		OsType:       pointer.To(osType),
	}

	securityEncryptionType := raw["security_encryption_type"].(string)
	if securityEncryptionType != "" {
		disk.ManagedDisk.SecurityProfile = &virtualmachines.VMDiskSecurityProfile{
			SecurityEncryptionType: pointer.ToEnum[virtualmachines.SecurityEncryptionTypes](securityEncryptionType),
		}
	}
	if secureVMDiskEncryptionId := raw["secure_vm_disk_encryption_set_id"].(string); secureVMDiskEncryptionId != "" {
		if virtualmachines.SecurityEncryptionTypesDiskWithVMGuestState != virtualmachines.SecurityEncryptionTypes(securityEncryptionType) {
			return nil, errors.New("`secure_vm_disk_encryption_set_id` can only be specified when `security_encryption_type` is set to `DiskWithVMGuestState`")
		}
		disk.ManagedDisk.SecurityProfile.DiskEncryptionSet = &virtualmachines.SubResource{
			Id: pointer.To(secureVMDiskEncryptionId),
		}
	}

	if osDiskSize := raw["disk_size_gb"].(int); osDiskSize > 0 {
		disk.DiskSizeGB = pointer.To(int64(osDiskSize))
	}

	if diffDiskSettingsRaw := raw["diff_disk_settings"].([]any); len(diffDiskSettingsRaw) > 0 {
		if caching != string(virtualmachines.CachingTypesReadOnly) {
			// Restriction per https://learn.microsoft.com/azure/virtual-machines/ephemeral-os-disks-deploy#vm-template-deployment
			return nil, errors.New("`diff_disk_settings` can only be set when `caching` is set to `ReadOnly`")
		}

		diffDiskRaw := diffDiskSettingsRaw[0].(map[string]any)
		disk.DiffDiskSettings = &virtualmachines.DiffDiskSettings{
			Option:    pointer.ToEnum[virtualmachines.DiffDiskOptions](diffDiskRaw["option"].(string)),
			Placement: pointer.ToEnum[virtualmachines.DiffDiskPlacement](diffDiskRaw["placement"].(string)),
		}
	}

	if id := raw["disk_encryption_set_id"].(string); id != "" {
		disk.ManagedDisk.DiskEncryptionSet = &virtualmachines.SubResource{
			Id: pointer.To(id),
		}
	}

	if name := raw["name"].(string); name != "" {
		disk.Name = pointer.To(name)
	}

	return &disk, nil
}

func FlattenVirtualMachineOSDisk(ctx context.Context, disksClient *disks.DisksClient, input *virtualmachines.OSDisk) ([]any, error) {
	if input == nil {
		return []any{}, nil
	}

	diffDiskSettings := make([]any, 0)
	if input.DiffDiskSettings != nil {
		placement := string(virtualmachines.DiffDiskPlacementCacheDisk)
		if input.DiffDiskSettings.Placement != nil {
			placement = string(*input.DiffDiskSettings.Placement)
		}

		diffDiskSettings = append(diffDiskSettings, map[string]any{
			"option":    pointer.FromEnum(input.DiffDiskSettings.Option),
			"placement": placement,
		})
	}

	diskSizeGb := 0
	if input.DiskSizeGB != nil && *input.DiskSizeGB != 0 {
		diskSizeGb = int(*input.DiskSizeGB)
	}

	name := pointer.From(input.Name)

	diskEncryptionSetId := ""
	storageAccountType := ""
	secureVMDiskEncryptionSetId := ""
	securityEncryptionType := ""
	osDiskId := ""

	if input.ManagedDisk != nil {
		storageAccountType = pointer.FromEnum(input.ManagedDisk.StorageAccountType)

		if input.ManagedDisk.Id != nil {
			id, err := commonids.ParseManagedDiskIDInsensitively(*input.ManagedDisk.Id)
			if err != nil {
				return nil, err
			}

			disk, err := disksClient.Get(ctx, *id)
			if err != nil {
				// turns out ephemeral disks aren't returned/available here
				if !response.WasNotFound(disk.HttpResponse) {
					return nil, err
				}
			}

			// Ephemeral Disks get an ARM ID but aren't available via the regular API
			// ergo fingers crossed we've got it from the resource because ¯\_(ツ)_/¯
			// where else we'd be able to pull it from
			if !response.WasNotFound(disk.HttpResponse) {
				// whilst this is available as `input.ManagedDisk.StorageAccountType` it's not returned there
				// however it's only available there for ephemeral os disks
				if disk.Model != nil && disk.Model.Sku != nil && storageAccountType == "" {
					storageAccountType = string(*disk.Model.Sku.Name)
				}

				// same goes for Disk Size GB apparently
				if diskSizeGb == 0 && disk.Model != nil && disk.Model.Properties != nil && disk.Model.Properties.DiskSizeGB != nil {
					diskSizeGb = int(*disk.Model.Properties.DiskSizeGB)
				}

				// same goes for Disk Encryption Set Id apparently
				if disk.Model != nil && disk.Model.Properties != nil && disk.Model.Properties.Encryption != nil && disk.Model.Properties.Encryption.DiskEncryptionSetId != nil {
					diskEncryptionSetId = *disk.Model.Properties.Encryption.DiskEncryptionSetId
				}
			}

			osDiskId = id.ID()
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
			"diff_disk_settings":               diffDiskSettings,
			"disk_encryption_set_id":           diskEncryptionSetId,
			"disk_size_gb":                     diskSizeGb,
			"id":                               osDiskId,
			"name":                             name,
			"storage_account_type":             storageAccountType,
			"secure_vm_disk_encryption_set_id": secureVMDiskEncryptionSetId,
			"security_encryption_type":         securityEncryptionType,
			"write_accelerator_enabled":        writeAcceleratorEnabled,
		},
	}, nil
}

func VirtualMachineOsImageNotificationSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"timeout": {
					Description: "Length of time a notification to be sent to the VM on the instance metadata server till the VM gets OS upgraded.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					Default:     "PT15M",
					ValidateFunc: validation.StringInSlice([]string{
						"PT15M",
					}, false),
				},
			},
		},
	}
}

func VirtualMachineTerminationNotificationSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		Computed: true, // azignore:AZS007 - pre-existing violation
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"enabled": {
					Description: "Whether the termination notification should be enabled on this Virtual Machine.",
					Type:        pluginsdk.TypeBool,
					Required:    true,
				},
				"timeout": {
					Description:  "Length of time (in minutes, between `5` and `15`) a notification to be sent to the VM on the instance metadata server till the VM gets deleted. The time duration should be specified in ISO 8601 format.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Default:      "PT5M",
					ValidateFunc: validation.ISO8601DurationBetween("PT5M", "PT15M"),
				},
			},
		},
	}
}

func ExpandOsImageNotificationProfile(input []any) *virtualmachines.OSImageNotificationProfile {
	if len(input) == 0 {
		return &virtualmachines.OSImageNotificationProfile{
			Enable: pointer.To(false),
		}
	}

	raw := input[0].(map[string]any)

	return &virtualmachines.OSImageNotificationProfile{
		Enable:           pointer.To(true),
		NotBeforeTimeout: pointer.To(raw["timeout"].(string)),
	}
}

func ExpandTerminateNotificationProfile(input []any) *virtualmachines.TerminateNotificationProfile {
	if len(input) == 0 {
		return &virtualmachines.TerminateNotificationProfile{
			Enable: pointer.To(false),
		}
	}

	raw := input[0].(map[string]any)

	return &virtualmachines.TerminateNotificationProfile{
		Enable:           pointer.To(raw["enabled"].(bool)),
		NotBeforeTimeout: pointer.To(raw["timeout"].(string)),
	}
}

func FlattenOsImageNotificationProfile(input *virtualmachines.OSImageNotificationProfile) []any {
	if input == nil || !pointer.From(input.Enable) {
		return []any{}
	}

	timeout := "PT15M"
	if input.NotBeforeTimeout != nil {
		timeout = *input.NotBeforeTimeout
	}

	return []any{
		map[string]any{
			"timeout": timeout,
		},
	}
}

func FlattenTerminateNotificationProfile(input *virtualmachines.TerminateNotificationProfile) []any {
	// if enabled is set to false, there will be no ScheduledEventsProfile in response, to avoid plan non empty when
	// a user explicitly set enabled to false, we need to assign a default block to this field

	enabled := false
	if input != nil && input.Enable != nil {
		enabled = *input.Enable
	}

	timeout := "PT5M"
	if input != nil && input.NotBeforeTimeout != nil {
		timeout = *input.NotBeforeTimeout
	}

	return []any{
		map[string]any{
			"enabled": enabled,
			"timeout": timeout,
		},
	}
}

func VirtualMachineGalleryApplicationSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 100,
		ConflictsWith: []string{
			"os_managed_disk_id",
		},
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"version_id": {
					Description:  "The Gallery Application Version resource ID.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: galleryapplicationversions.ValidateApplicationVersionID,
				},

				"automatic_upgrade_enabled": {
					Description: "Whether the version will be automatically updated for the VM when a new Gallery Application Version is available in PIR/SIG.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},

				// Example: https://mystorageaccount.blob.core.windows.net/configurations/settings.config
				"configuration_blob_uri": {
					Description:  "The URI to an Azure Blob that will replace the default configuration for the package if provided.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.IsURLWithHTTPorHTTPS,
				},

				"order": {
					Description:  "The order in which the packages have to be installed.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					Default:      0,
					ValidateFunc: validation.IntBetween(0, math.MaxInt32),
				},

				// NOTE: Per the service team, "this is a pass through value that we just add to the model but don't depend on. It can be any string."
				"tag": {
					Description:  "A passthrough value for more generic context. This field can be any valid `string` value.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"treat_failure_as_deployment_failure_enabled": {
					Description: "Whether any failure for any operation in the VmApplication will fail the deployment of the VM.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},
			},
		},
	}
}

func ExpandVirtualMachineGalleryApplication(input []any) *[]virtualmachines.VMGalleryApplication {
	out := make([]virtualmachines.VMGalleryApplication, 0)
	if len(input) == 0 {
		return &out
	}

	for _, v := range input {
		config := v.(map[string]any)
		app := &virtualmachines.VMGalleryApplication{
			PackageReferenceId:              config["version_id"].(string),
			ConfigurationReference:          pointer.To(config["configuration_blob_uri"].(string)),
			Order:                           pointer.To(int64(config["order"].(int))),
			Tags:                            pointer.To(config["tag"].(string)),
			EnableAutomaticUpgrade:          pointer.To(config["automatic_upgrade_enabled"].(bool)),
			TreatFailureAsDeploymentFailure: pointer.To(config["treat_failure_as_deployment_failure_enabled"].(bool)),
		}

		out = append(out, *app)
	}

	return &out
}

func FlattenVirtualMachineGalleryApplication(input *[]virtualmachines.VMGalleryApplication) []any {
	if len(*input) == 0 {
		return []any{}
	}

	out := make([]any, 0)

	for _, v := range *input {
		var packageReferenceId, configurationReference, tag string
		var order int
		var automaticUpgradeEnabled, treatFailureAsDeploymentFailureEnabled bool

		packageReferenceId = v.PackageReferenceId

		if v.ConfigurationReference != nil {
			configurationReference = *v.ConfigurationReference
		}

		if v.EnableAutomaticUpgrade != nil {
			automaticUpgradeEnabled = *v.EnableAutomaticUpgrade
		}

		if v.Order != nil {
			order = int(*v.Order)
		}

		if v.Tags != nil {
			tag = *v.Tags
		}

		if v.TreatFailureAsDeploymentFailure != nil {
			treatFailureAsDeploymentFailureEnabled = *v.TreatFailureAsDeploymentFailure
		}

		app := map[string]any{
			"version_id":                packageReferenceId,
			"automatic_upgrade_enabled": automaticUpgradeEnabled,
			"configuration_blob_uri":    configurationReference,
			"order":                     order,
			"tag":                       tag,
			"treat_failure_as_deployment_failure_enabled": treatFailureAsDeploymentFailureEnabled,
		}

		out = append(out, app)
	}

	return out
}

func ExpandVirtualMachineSecurityProfile(input []any, securityEncryptionType string) (*virtualmachines.SecurityProfile, error) {
	encryptionType := virtualmachines.SecurityEncryptionTypes(securityEncryptionType)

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
		if encryptionType == virtualmachines.SecurityEncryptionTypesDiskWithVMGuestState && !secureBoot {
			return nil, fmt.Errorf("`security_profile.0.secure_boot_enabled` must be set to `true` when `os_disk.0.security_encryption_type` is set to `DiskWithVMGuestState`")
		}
		if !vtpm {
			return nil, fmt.Errorf("`security_profile.0.vtpm_enabled` must be set to `true` when `os_disk.0.security_encryption_type` is set")
		}
		if securityType != string(virtualmachines.SecurityTypesConfidentialVM) {
			return nil, fmt.Errorf("`security_profile.0.security_type` must be set to `%s` when `os_disk.0.security_encryption_type` is set", virtualmachines.SecurityTypesConfidentialVM)
		}
	} else if (secureBoot || vtpm) && securityType == "" {
		return nil, fmt.Errorf("`security_profile.0.security_type` must be set to `%s` or `%s` when `security_profile.0.secure_boot_enabled` or `security_profile.0.vtpm_enabled` is set to `true`", virtualmachines.SecurityTypesTrustedLaunch, virtualmachines.SecurityTypesConfidentialVM)
	}

	profile := &virtualmachines.SecurityProfile{
		EncryptionAtHost: pointer.To(encryptionAtHost),
	}
	if securityType != "" {
		profile.SecurityType = pointer.To(virtualmachines.SecurityTypes(securityType))
	}
	if secureBoot || vtpm {
		profile.UefiSettings = &virtualmachines.UefiSettings{
			SecureBootEnabled: pointer.To(secureBoot),
			VTpmEnabled:       pointer.To(vtpm),
		}
	}
	return profile, nil
}

func FlattenVirtualMachineSecurityProfile(profile *virtualmachines.SecurityProfile, d *pluginsdk.ResourceData) []any {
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
