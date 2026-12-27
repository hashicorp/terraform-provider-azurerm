// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package managed_devops_pool

import (
	"encoding/json"
	"regexp"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/devopsinfrastructure/2025-09-20/pools"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/manageddevopspools/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/manageddevopspools/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func manualResourcePredictionSchema(parentPath string) *pluginsdk.Schema {
	basePath := parentPath + ".manual_resource_prediction.0."
	allScheduleFields := []string{
		basePath + "all_week_schedule",
		basePath + "sunday_schedule",
		basePath + "monday_schedule",
		basePath + "tuesday_schedule",
		basePath + "wednesday_schedule",
		basePath + "thursday_schedule",
		basePath + "friday_schedule",
		basePath + "saturday_schedule",
	}

	return &pluginsdk.Schema{
		Type:          pluginsdk.TypeList,
		Optional:      true,
		MaxItems:      1,
		ConflictsWith: []string{parentPath + ".automatic_resource_prediction"},
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"time_zone_name": {
					Description:  "The time zone for the predictions data to be provisioned at.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Default:      "UTC",
					ValidateFunc: validate.ResourcePredictionsProfileTimeZone(),
				},

				"all_week_schedule": {
					Description:  "A number of agents available 24/7 all week.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntAtLeast(1),
					ConflictsWith: []string{
						basePath + "sunday_schedule",
						basePath + "monday_schedule",
						basePath + "tuesday_schedule",
						basePath + "wednesday_schedule",
						basePath + "thursday_schedule",
						basePath + "friday_schedule",
						basePath + "saturday_schedule",
					},
					AtLeastOneOf: allScheduleFields,
				},

				"sunday_schedule": dayScheduleSchemaOptional(allScheduleFields, basePath+"all_week_schedule"),

				"monday_schedule": dayScheduleSchemaOptional(allScheduleFields, basePath+"all_week_schedule"),

				"tuesday_schedule": dayScheduleSchemaOptional(allScheduleFields, basePath+"all_week_schedule"),

				"wednesday_schedule": dayScheduleSchemaOptional(allScheduleFields, basePath+"all_week_schedule"),

				"thursday_schedule": dayScheduleSchemaOptional(allScheduleFields, basePath+"all_week_schedule"),

				"friday_schedule": dayScheduleSchemaOptional(allScheduleFields, basePath+"all_week_schedule"),

				"saturday_schedule": dayScheduleSchemaOptional(allScheduleFields, basePath+"all_week_schedule"),
			},
		},
	}
}

// Kept as a block for symmetry with manual_resource_prediction and to support ConflictsWith between the two prediction modes
func automaticResourcePredictionSchema(parentPath string) *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:          pluginsdk.TypeList,
		Optional:      true,
		MaxItems:      1,
		ConflictsWith: []string{parentPath + ".manual_resource_prediction"},
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"prediction_preference": {
					Description:  "The desired balance between cost and performance.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Default:      string(pools.PredictionPreferenceBalanced),
					ValidateFunc: validation.StringInSlice(pools.PossibleValuesForPredictionPreference(), false),
				},
			},
		},
	}
}

func dayScheduleSchemaOptional(atLeastOneOf []string, conflictsWith ...string) *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:          pluginsdk.TypeSet,
		Optional:      true,
		ConflictsWith: conflictsWith,
		AtLeastOneOf:  atLeastOneOf,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"time": {
					Description: "The time of day at which the agent count changes, in 24-hour format `HH:MM:SS`.",
					Type:        pluginsdk.TypeString,
					Required:    true,
					ValidateFunc: validation.StringMatch(
						regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d:[0-5]\d$`),
						"must be a valid 24-hour time in format HH:MM:SS",
					),
				},

				"count": {
					Description:  "The number of standby agents to provision at this time.",
					Type:         pluginsdk.TypeInt,
					Required:     true,
					ValidateFunc: validation.IntAtLeast(0),
				},
			},
		},
	}
}

func dayScheduleSchemaComputed() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeSet,
		Computed: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"time": {
					Description: "The time of day at which the agent count changes, in 24-hour format `HH:MM:SS`.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"count": {
					Description: "The number of standby agents provisioned at this time.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},
			},
		},
	}
}

func manualResourcePredictionSchemaComputed() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Computed: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"time_zone_name": {
					Description: "The time zone for the predictions data to be provisioned at.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"all_week_schedule": {
					Description: "A number of agents available 24/7 all week.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"sunday_schedule": dayScheduleSchemaComputed(),

				"monday_schedule": dayScheduleSchemaComputed(),

				"tuesday_schedule": dayScheduleSchemaComputed(),

				"wednesday_schedule": dayScheduleSchemaComputed(),

				"thursday_schedule": dayScheduleSchemaComputed(),

				"friday_schedule": dayScheduleSchemaComputed(),

				"saturday_schedule": dayScheduleSchemaComputed(),
			},
		},
	}
}

func automaticResourcePredictionSchemaComputed() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Computed: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"prediction_preference": {
					Description: "The desired balance between cost and performance.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
			},
		},
	}
}

func expandStatefulAgentModel(input []helpers.StatefulAgentModel) pools.AgentProfile {
	stateful := &pools.Stateful{
		Kind: "Stateful",
	}

	if len(input) == 0 {
		return stateful
	}

	agentProfile := input[0]

	stateful.GracePeriodTimeSpan = pointer.To(agentProfile.GracePeriodTimeSpan)
	stateful.MaxAgentLifetime = pointer.To(agentProfile.MaximumAgentLifetime)

	if len(agentProfile.ManualResourcePrediction) > 0 {
		manualResourcePrediction := agentProfile.ManualResourcePrediction[0]

		resourcePredictions := expandResourcePredictionsModel(manualResourcePrediction)
		if resourcePredictions != nil {
			stateful.ResourcePredictions = pointer.To(any(*resourcePredictions))
		}

		stateful.ResourcePredictionsProfile = &pools.ManualResourcePredictionsProfile{
			Kind: pools.ResourcePredictionsProfileTypeManual,
		}
	} else if len(agentProfile.AutomaticResourcePrediction) > 0 {
		automaticResourcePrediction := agentProfile.AutomaticResourcePrediction[0]

		automaticPredictionProfile := &pools.AutomaticResourcePredictionsProfile{
			Kind: pools.ResourcePredictionsProfileTypeAutomatic,
		}

		if automaticResourcePrediction.PredictionPreference != "" {
			automaticPredictionProfile.PredictionPreference = pointer.ToEnum[pools.PredictionPreference](automaticResourcePrediction.PredictionPreference)
		}

		stateful.ResourcePredictionsProfile = automaticPredictionProfile
	}

	return stateful
}

func expandStatelessAgentModel(input []helpers.StatelessAgentModel) pools.AgentProfile {
	stateless := &pools.StatelessAgentProfile{
		Kind: "Stateless",
	}

	if len(input) == 0 {
		return stateless
	}

	agentProfile := input[0]

	if len(agentProfile.ManualResourcePrediction) > 0 {
		manualResourcePrediction := agentProfile.ManualResourcePrediction[0]

		resourcePredictions := expandResourcePredictionsModel(manualResourcePrediction)
		if resourcePredictions != nil {
			stateless.ResourcePredictions = pointer.To(any(*resourcePredictions))
		}

		stateless.ResourcePredictionsProfile = &pools.ManualResourcePredictionsProfile{
			Kind: pools.ResourcePredictionsProfileTypeManual,
		}
	} else if len(agentProfile.AutomaticResourcePrediction) > 0 {
		automaticPredictionProfile := &pools.AutomaticResourcePredictionsProfile{
			Kind: pools.ResourcePredictionsProfileTypeAutomatic,
		}

		automaticResourcePrediction := agentProfile.AutomaticResourcePrediction[0]
		if automaticResourcePrediction.PredictionPreference != "" {
			automaticPredictionProfile.PredictionPreference = pointer.ToEnum[pools.PredictionPreference](automaticResourcePrediction.PredictionPreference)
		}

		stateless.ResourcePredictionsProfile = automaticPredictionProfile
	}

	return stateless
}

func expandResourcePredictionsModel(input helpers.ManualResourcePredictionModel) *helpers.ResourcePredictionsSdkModel {
	daysData := []map[string]int64{{"00:00:00": input.AllWeekSchedule}}

	if input.AllWeekSchedule == 0 {
		daysData = []map[string]int64{
			expandDaySchedule(input.SundaySchedule),
			expandDaySchedule(input.MondaySchedule),
			expandDaySchedule(input.TuesdaySchedule),
			expandDaySchedule(input.WednesdaySchedule),
			expandDaySchedule(input.ThursdaySchedule),
			expandDaySchedule(input.FridaySchedule),
			expandDaySchedule(input.SaturdaySchedule),
		}
	}

	return &helpers.ResourcePredictionsSdkModel{
		DaysData: daysData,
		TimeZone: input.TimeZoneName,
	}
}

func expandDaySchedule(input []helpers.DayScheduleModel) map[string]int64 {
	m := make(map[string]int64, len(input))
	for _, entry := range input {
		m[entry.Time] = entry.Count
	}
	return m
}

func expandAzureDevOpsOrganizationModel(input []helpers.AzureDevOpsOrganizationModel) pools.OrganizationProfile {
	if len(input) == 0 {
		return nil
	}

	organizationProfile := input[0]
	poolOrganizations := []pools.Organization{}
	for _, org := range organizationProfile.Organizations {
		poolOrganization := pools.Organization{
			Url:         org.Url,
			Projects:    pointer.To(org.Projects),
			Parallelism: pointer.To(org.Parallelism),
		}

		poolOrganizations = append(poolOrganizations, poolOrganization)
	}

	azureDevOpsOrganizationProfile := pools.AzureDevOpsOrganizationProfile{
		Organizations: poolOrganizations,
	}

	if len(organizationProfile.Permission) > 0 {
		permissionProfile := organizationProfile.Permission[0]
		poolPermissionProfile := &pools.AzureDevOpsPermissionProfile{
			Kind: pools.AzureDevOpsPermissionType(permissionProfile.Kind),
		}

		if poolPermissionProfile.Kind == pools.AzureDevOpsPermissionTypeSpecificAccounts && len(permissionProfile.AdministratorAccounts) > 0 {
			adminAccounts := permissionProfile.AdministratorAccounts[0]
			poolPermissionProfile.Groups = pointer.To(adminAccounts.Groups)
			poolPermissionProfile.Users = pointer.To(adminAccounts.Users)
		}

		azureDevOpsOrganizationProfile.PermissionProfile = poolPermissionProfile
	}

	return azureDevOpsOrganizationProfile
}

func expandVirtualMachineScaleSetFabricModel(input []helpers.VirtualMachineScaleSetFabricModel) pools.FabricProfile {
	if len(input) == 0 {
		return nil
	}

	fabricProfile := input[0]
	vmssFabricProfile := pools.VMSSFabricProfile{
		Images:         expandImageModel(fabricProfile.Images),
		OsProfile:      expandSecurityModel(fabricProfile.Security),
		Sku:            pools.DevOpsAzureSku{Name: fabricProfile.SkuName},
		StorageProfile: expandStorageModel(fabricProfile.OsDiskStorageAccountType, fabricProfile.Storage),
	}

	if fabricProfile.SubnetId != "" {
		vmssFabricProfile.NetworkProfile = &pools.NetworkProfile{
			SubnetId: pointer.To(fabricProfile.SubnetId),
		}
	}

	return vmssFabricProfile
}

func expandImageModel(input []helpers.ImageModel) []pools.PoolImage {
	output := []pools.PoolImage{}

	for _, image := range input {
		poolImage := pools.PoolImage{}

		if len(image.Aliases) > 0 {
			poolImage.Aliases = pointer.To(image.Aliases)
		}

		if image.Buffer != "" {
			poolImage.Buffer = pointer.To(image.Buffer)
		}

		// Only apply well_known_image_name or resource_id if they are set, otherwise SDK may throw error
		if image.WellKnownImageName != "" {
			poolImage.WellKnownImageName = pointer.To(image.WellKnownImageName)
		}

		if image.Id != "" {
			poolImage.ResourceId = pointer.To(image.Id)
		}

		output = append(output, poolImage)
	}

	return output
}

func expandSecurityModel(input []helpers.SecurityModel) *pools.OsProfile {
	if len(input) == 0 {
		return nil
	}

	security := input[0]
	logonType := pools.LogonTypeService
	if security.InteractiveLogonEnabled {
		logonType = pools.LogonTypeInteractive
	}
	return &pools.OsProfile{
		LogonType:                 &logonType,
		SecretsManagementSettings: expandKeyVaultManagementSettingsModel(security.KeyVaultManagementSettings),
	}
}

func expandStorageModel(osDiskStorageAccountType string, input []helpers.StorageModel) *pools.StorageProfile {
	output := &pools.StorageProfile{
		OsDiskStorageAccountType: pointer.ToEnum[pools.OsDiskStorageAccountType](osDiskStorageAccountType),
	}

	if len(input) > 0 {
		disk := input[0]

		cachingType := pools.CachingTypeNone
		if disk.Caching != "" {
			cachingType = pools.CachingType(disk.Caching)
		}

		diskOut := pools.DataDisk{
			Caching:            pointer.To(cachingType),
			DiskSizeGiB:        pointer.To(disk.DiskSizeInGB),
			DriveLetter:        pointer.To(disk.DriveLetter),
			StorageAccountType: pointer.ToEnum[pools.StorageAccountType](disk.StorageAccountType),
		}
		output.DataDisks = &[]pools.DataDisk{diskOut}
	}

	return output
}

func expandKeyVaultManagementSettingsModel(input []helpers.KeyVaultManagementSettingsModel) *pools.SecretsManagementSettings {
	if len(input) == 0 {
		return nil
	}

	keyVaultManagementSettings := input[0]
	output := &pools.SecretsManagementSettings{
		KeyExportable:        keyVaultManagementSettings.KeyExportable,
		ObservedCertificates: keyVaultManagementSettings.KeyVaultCertificateIds,
	}

	if keyVaultManagementSettings.CertificateStoreLocation != "" {
		output.CertificateStoreLocation = pointer.To(keyVaultManagementSettings.CertificateStoreLocation)
	}

	if keyVaultManagementSettings.CertificateStoreName != "" {
		output.CertificateStoreName = pointer.ToEnum[pools.CertificateStoreNameOption](keyVaultManagementSettings.CertificateStoreName)
	}

	return output
}

func flattenStatefulAgentToModel(input pools.Stateful) []helpers.StatefulAgentModel {
	statefulAgentModel := helpers.StatefulAgentModel{
		GracePeriodTimeSpan:  pointer.From(input.GracePeriodTimeSpan),
		MaximumAgentLifetime: pointer.From(input.MaxAgentLifetime),
	}

	if input.ResourcePredictionsProfile != nil {
		if automatic, ok := input.ResourcePredictionsProfile.(pools.AutomaticResourcePredictionsProfile); ok {
			statefulAgentModel.AutomaticResourcePrediction = []helpers.AutomaticResourcePredictionModel{
				{
					PredictionPreference: pointer.FromEnum(automatic.PredictionPreference),
				},
			}
		} else if _, ok := input.ResourcePredictionsProfile.(pools.ManualResourcePredictionsProfile); ok {
			manualProfile := helpers.ManualResourcePredictionModel{}

			if input.ResourcePredictions != nil {
				manualProfile = flattenManualResourcePredictionsModel(pointer.From(input.ResourcePredictions))
			}

			statefulAgentModel.ManualResourcePrediction = []helpers.ManualResourcePredictionModel{manualProfile}
		}
	}

	return []helpers.StatefulAgentModel{statefulAgentModel}
}

func flattenStatelessAgentToModel(input pools.StatelessAgentProfile) []helpers.StatelessAgentModel {
	statelessAgentModel := helpers.StatelessAgentModel{}

	if input.ResourcePredictionsProfile != nil {
		if automatic, ok := input.ResourcePredictionsProfile.(pools.AutomaticResourcePredictionsProfile); ok {
			statelessAgentModel.AutomaticResourcePrediction = []helpers.AutomaticResourcePredictionModel{
				{
					PredictionPreference: pointer.FromEnum(automatic.PredictionPreference),
				},
			}
		} else if _, ok := input.ResourcePredictionsProfile.(pools.ManualResourcePredictionsProfile); ok {
			manualProfile := helpers.ManualResourcePredictionModel{}

			if input.ResourcePredictions != nil {
				manualProfile = flattenManualResourcePredictionsModel(pointer.From(input.ResourcePredictions))
			}

			statelessAgentModel.ManualResourcePrediction = []helpers.ManualResourcePredictionModel{manualProfile}
		}
	}
	return []helpers.StatelessAgentModel{statelessAgentModel}
}

func flattenManualResourcePredictionsModel(input any) helpers.ManualResourcePredictionModel {
	manualProfile := helpers.ManualResourcePredictionModel{}

	if input == nil {
		return manualProfile
	}

	jsonBytes, err := json.Marshal(input)
	if err != nil {
		return manualProfile
	}

	var sdkModel helpers.ResourcePredictionsSdkModel
	if err := json.Unmarshal(jsonBytes, &sdkModel); err != nil {
		return manualProfile
	}

	manualProfile.TimeZoneName = sdkModel.TimeZone

	if len(sdkModel.DaysData) == 1 {
		for _, count := range sdkModel.DaysData[0] {
			manualProfile.AllWeekSchedule = count
			break
		}
	} else if len(sdkModel.DaysData) == 7 {
		manualProfile.SundaySchedule = flattenDaySchedule(sdkModel.DaysData[0])
		manualProfile.MondaySchedule = flattenDaySchedule(sdkModel.DaysData[1])
		manualProfile.TuesdaySchedule = flattenDaySchedule(sdkModel.DaysData[2])
		manualProfile.WednesdaySchedule = flattenDaySchedule(sdkModel.DaysData[3])
		manualProfile.ThursdaySchedule = flattenDaySchedule(sdkModel.DaysData[4])
		manualProfile.FridaySchedule = flattenDaySchedule(sdkModel.DaysData[5])
		manualProfile.SaturdaySchedule = flattenDaySchedule(sdkModel.DaysData[6])
	}

	return manualProfile
}

func flattenDaySchedule(input map[string]int64) []helpers.DayScheduleModel {
	output := make([]helpers.DayScheduleModel, 0, len(input))
	for t, count := range input {
		output = append(output, helpers.DayScheduleModel{Time: t, Count: count})
	}

	return output
}

func flattenAzureDevOpsOrganizationToModel(input pools.AzureDevOpsOrganizationProfile) []helpers.AzureDevOpsOrganizationModel {
	organizationModel := helpers.AzureDevOpsOrganizationModel{
		Organizations: flattenOrganizationsToModel(input.Organizations),
	}

	if input.PermissionProfile != nil {
		permission := helpers.AzureDevOpsPermissionModel{
			Kind: string(input.PermissionProfile.Kind),
		}

		if input.PermissionProfile.Kind == pools.AzureDevOpsPermissionTypeSpecificAccounts {
			adminAccounts := helpers.AzureDevOpsAdministratorAccountsModel{
				Groups: pointer.From(input.PermissionProfile.Groups),
				Users:  pointer.From(input.PermissionProfile.Users),
			}
			permission.AdministratorAccounts = []helpers.AzureDevOpsAdministratorAccountsModel{adminAccounts}
		}

		organizationModel.Permission = []helpers.AzureDevOpsPermissionModel{permission}
	}

	return []helpers.AzureDevOpsOrganizationModel{organizationModel}
}

func flattenOrganizationsToModel(input []pools.Organization) []helpers.OrganizationModel {
	output := []helpers.OrganizationModel{}

	for _, org := range input {
		organizationModel := helpers.OrganizationModel{
			Parallelism: pointer.From(org.Parallelism),
			Projects:    pointer.From(org.Projects),
			Url:         org.Url,
		}
		output = append(output, organizationModel)
	}

	return output
}

func flattenVirtualMachineScaleSetFabricToModel(input pools.VMSSFabricProfile) []helpers.VirtualMachineScaleSetFabricModel {
	vmssFabricModel := helpers.VirtualMachineScaleSetFabricModel{
		Images:                   flattenImagesToModel(input.Images),
		SkuName:                  input.Sku.Name,
		OsDiskStorageAccountType: flattenOsDiskStorageAccountType(input.StorageProfile),
		Security:                 flattenSecurityToModel(input.OsProfile),
		Storage:                  flattenStorageToModel(input.StorageProfile),
	}

	if input.NetworkProfile != nil {
		vmssFabricModel.SubnetId = pointer.From(input.NetworkProfile.SubnetId)
	}

	return []helpers.VirtualMachineScaleSetFabricModel{vmssFabricModel}
}

func flattenSecurityToModel(input *pools.OsProfile) []helpers.SecurityModel {
	if input == nil {
		return []helpers.SecurityModel{}
	}

	interactiveLogonEnabled := pointer.From(input.LogonType) == pools.LogonTypeInteractive
	keyVaultManagementSettings := flattenKeyVaultManagementSettingsToModel(input.SecretsManagementSettings)
	if !interactiveLogonEnabled && len(keyVaultManagementSettings) == 0 {
		return []helpers.SecurityModel{}
	}

	securityModel := helpers.SecurityModel{
		InteractiveLogonEnabled:    interactiveLogonEnabled,
		KeyVaultManagementSettings: keyVaultManagementSettings,
	}

	return []helpers.SecurityModel{securityModel}
}

func flattenKeyVaultManagementSettingsToModel(input *pools.SecretsManagementSettings) []helpers.KeyVaultManagementSettingsModel {
	if input == nil {
		return []helpers.KeyVaultManagementSettingsModel{}
	}

	keyvaultManagementSettingsModel := helpers.KeyVaultManagementSettingsModel{
		CertificateStoreLocation: pointer.From(input.CertificateStoreLocation),
		KeyExportable:            input.KeyExportable,
		KeyVaultCertificateIds:   input.ObservedCertificates,
	}

	if input.CertificateStoreName != nil {
		keyvaultManagementSettingsModel.CertificateStoreName = pointer.FromEnum(input.CertificateStoreName)
	}

	return []helpers.KeyVaultManagementSettingsModel{keyvaultManagementSettingsModel}
}

func flattenImagesToModel(input []pools.PoolImage) []helpers.ImageModel {
	output := []helpers.ImageModel{}

	for _, image := range input {
		imageModel := helpers.ImageModel{
			Aliases:            pointer.From(image.Aliases),
			Buffer:             pointer.From(image.Buffer),
			WellKnownImageName: pointer.From(image.WellKnownImageName),
		}

		if image.ResourceId != nil {
			imageModel.Id = pointer.From(image.ResourceId)
		}

		output = append(output, imageModel)
	}

	return output
}

func flattenOsDiskStorageAccountType(input *pools.StorageProfile) string {
	if input == nil || input.OsDiskStorageAccountType == nil {
		return string(pools.OsDiskStorageAccountTypeStandard)
	}
	return pointer.FromEnum(input.OsDiskStorageAccountType)
}

func flattenStorageToModel(input *pools.StorageProfile) []helpers.StorageModel {
	if input == nil || input.DataDisks == nil || len(pointer.From(input.DataDisks)) == 0 {
		return []helpers.StorageModel{}
	}

	disk := pointer.From(input.DataDisks)[0]

	caching := ""
	if v := pointer.From(disk.Caching); v != pools.CachingTypeNone {
		caching = string(v)
	}

	return []helpers.StorageModel{{
		Caching:            caching,
		DiskSizeInGB:       pointer.From(disk.DiskSizeGiB),
		DriveLetter:        pointer.From(disk.DriveLetter),
		StorageAccountType: pointer.FromEnum(disk.StorageAccountType),
	}}
}
