// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"bytes"
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/resources/2020-10-01/deploymentscripts"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	resourceClient "github.com/hashicorp/terraform-provider-azurerm/internal/services/resource/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/resource/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

type DeploymentScriptKind string

const (
	AzurePowerShellKind DeploymentScriptKind = "AzurePowerShell"
	AzureCliKind        DeploymentScriptKind = "AzureCli"
)

type ResourceDeploymentScriptModel struct {
	Name                   string                             `tfschema:"name"`
	ResourceGroupName      string                             `tfschema:"resource_group_name"`
	Arguments              string                             `tfschema:"command_line"`
	Version                string                             `tfschema:"version"`
	CleanupPreference      deploymentscripts.CleanupOptions   `tfschema:"cleanup_preference"`
	ContainerSettings      []ContainerConfigurationModel      `tfschema:"container"`
	EnvironmentVariables   []EnvironmentVariableModel         `tfschema:"environment_variable"`
	ForceUpdateTag         string                             `tfschema:"force_update_tag"`
	Location               string                             `tfschema:"location"`
	PrimaryScriptUri       string                             `tfschema:"primary_script_uri"`
	RetentionInterval      string                             `tfschema:"retention_interval"`
	ScriptContent          string                             `tfschema:"script_content"`
	StorageAccountSettings []StorageAccountConfigurationModel `tfschema:"storage_account"`
	SupportingScriptUris   []string                           `tfschema:"supporting_script_uris"`
	Tags                   map[string]string                  `tfschema:"tags"`
	Timeout                string                             `tfschema:"timeout"`
	Outputs                string                             `tfschema:"outputs"`
}

type ContainerConfigurationModel struct {
	ContainerGroupName string `tfschema:"container_group_name"`
}

type EnvironmentVariableModel struct {
	Name        string `tfschema:"name"`
	SecureValue string `tfschema:"secure_value"`
	Value       string `tfschema:"value"`
}

type StorageAccountConfigurationModel struct {
	StorageAccountKey  string `tfschema:"key"`
	StorageAccountName string `tfschema:"name"`
}

type ResourceDeploymentScriptPatchModel struct {
	Tags map[string]string `tfschema:"tags"`
}

func GetDeploymentScriptArguments(kind DeploymentScriptKind) map[string]*pluginsdk.Schema {
	result := map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name which should be used for this Resource Deployment Script. The name length must be from 1 to 260 characters. The name can only contain alphanumeric, underscore, parentheses, hyphen and period, and it cannot end with a period.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringMatch(
				regexp.MustCompile(`^[a-zA-Z0-9_()-.]{0,259}[a-zA-Z0-9_()-]$`),
				`The name length must be from 1 to 260 characters. The name can only contain alphanumeric, underscore, parentheses, hyphen and period, and it cannot end with a period.`,
			),
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"location": commonschema.Location(),

		"retention_interval": {
			Description:  "Interval for which the service retains the script resource after it reaches a terminal state. Resource will be deleted when this duration expires. The time duration should be between `1` hour and `26` hours (inclusive) and should be specified in ISO 8601 format.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.ISO8601DurationBetween("PT1H", "P1DT2H"),
		},

		"command_line": {
			Description:  "Command line arguments to pass to the script.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"cleanup_preference": {
			Description:  "The cleanup preference when the script execution gets in a terminal state.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			Default:      string(deploymentscripts.CleanupOptionsAlways),
			ValidateFunc: validation.StringInSlice(deploymentscripts.PossibleValuesForCleanupOptions(), false),
		},

		"container": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			ForceNew: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"container_group_name": {
						Description:  "Container Group name, if not specified then the name will get auto-generated. For more information, refer to the [Container Configuration](https://learn.microsoft.com/rest/api/resources/deployment-scripts/create?tabs=HTTP#containerconfiguration) documentation.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
				},
			},
		},

		"environment_variable": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			ForceNew: true,
			Set:      HashEnvironmentVariables,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description:  "The name of the environment variable.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"secure_value": {
						Description:  "The value of the secure environment variable.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Sensitive:    true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"value": {
						Description:  "The value of the environment variable.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
				},
			},
		},

		"force_update_tag": {
			Description:  "Gets or sets how the deployment script should be forced to execute even if the script resource has not changed. Can be current time stamp or a GUID.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"identity": commonschema.UserAssignedIdentityOptionalForceNew(),

		"primary_script_uri": {
			Description:  "URI for the script. This is the entry point for the external script.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
			ExactlyOneOf: []string{"primary_script_uri", "script_content"},
		},

		"script_content": {
			Description:  "Script body.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
			ExactlyOneOf: []string{"primary_script_uri", "script_content"},
		},

		"storage_account": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			ForceNew: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"key": {
						Description:  "The Storage Account access key.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						Sensitive:    true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"name": {
						Description:  "The Storage Account name.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
				},
			},
		},

		"supporting_script_uris": {
			Description: "Supporting files for the external script.",
			Type:        pluginsdk.TypeList,
			Optional:    true,
			ForceNew:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"timeout": {
			Description:  "Maximum allowed script execution time specified in ISO 8601 format. Needs to be greater than 0 and smaller than 1 day.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			Default:      "P1D",
			ValidateFunc: validation.ISO8601DurationBetween("PT1S", "P1D"),
		},

		"tags": commonschema.Tags(),
	}

	if kind == AzurePowerShellKind {
		result["version"] = &pluginsdk.Schema{
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.ResourceDeploymentScriptAzurePowerShellVersion,
		}
	} else {
		result["version"] = &pluginsdk.Schema{
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.ResourceDeploymentScriptAzureCliVersion,
		}
	}

	return result
}

func GetDeploymentScriptAttributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"outputs": {
			Description: "List of script outputs.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}

func UpdateDeploymentScript() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := resourceClient.From(metadata.Client).DeploymentScriptsClient

			id, err := deploymentscripts.ParseDeploymentScriptID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			var model ResourceDeploymentScriptPatchModel
			if err := metadata.Decode(&model); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			properties := &deploymentscripts.DeploymentScriptUpdateParameter{}

			if metadata.ResourceData.HasChange("tags") {
				tagValue := make(map[string]string)
				if model.Tags != nil {
					tagValue = model.Tags
				}

				properties.Tags = &tagValue
			}

			if _, err := client.Update(ctx, *id, *properties); err != nil {
				return fmt.Errorf("updating %s: %+v", *id, err)
			}

			return nil
		},
	}
}

func DeleteDeploymentScript() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := resourceClient.From(metadata.Client).DeploymentScriptsClient

			id, err := deploymentscripts.ParseDeploymentScriptID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			if _, err := client.Delete(ctx, *id); err != nil {
				return fmt.Errorf("deleting %s: %+v", id, err)
			}

			return nil
		},
	}
}

func ExpandContainerConfigurationModel(inputList []ContainerConfigurationModel) *deploymentscripts.ContainerConfiguration {
	if len(inputList) == 0 {
		return nil
	}

	input := &inputList[0]
	output := deploymentscripts.ContainerConfiguration{}

	if input.ContainerGroupName != "" {
		output.ContainerGroupName = &input.ContainerGroupName
	}

	return &output
}

func ExpandEnvironmentVariableModelArray(inputList []EnvironmentVariableModel) *[]deploymentscripts.EnvironmentVariable {
	outputList := make([]deploymentscripts.EnvironmentVariable, 0, len(inputList))
	for _, v := range inputList {
		input := v
		output := deploymentscripts.EnvironmentVariable{
			Name: input.Name,
		}

		if input.SecureValue != "" {
			output.SecureValue = &input.SecureValue
		}

		if input.Value != "" {
			output.Value = &input.Value
		}

		outputList = append(outputList, output)
	}

	return &outputList
}

func ExpandStorageAccountConfigurationModel(inputList []StorageAccountConfigurationModel) *deploymentscripts.StorageAccountConfiguration {
	if len(inputList) == 0 {
		return nil
	}

	input := &inputList[0]
	output := deploymentscripts.StorageAccountConfiguration{}

	if input.StorageAccountKey != "" {
		output.StorageAccountKey = &input.StorageAccountKey
	}

	if input.StorageAccountName != "" {
		output.StorageAccountName = &input.StorageAccountName
	}

	return &output
}

func FlattenContainerConfigurationModel(input *deploymentscripts.ContainerConfiguration) []ContainerConfigurationModel {
	var outputList []ContainerConfigurationModel
	if input == nil {
		return []ContainerConfigurationModel{}
	}

	if input.ContainerGroupName != nil {
		output := ContainerConfigurationModel{
			ContainerGroupName: *input.ContainerGroupName,
		}
		outputList = append(outputList, output)
	}

	return outputList
}

func FlattenEnvironmentVariableModelArray(inputList *[]deploymentscripts.EnvironmentVariable, originalList []EnvironmentVariableModel) []EnvironmentVariableModel {
	if inputList == nil {
		return []EnvironmentVariableModel{}
	}

	outputList := make([]EnvironmentVariableModel, 0, len(*inputList))
	for _, input := range *inputList {
		output := EnvironmentVariableModel{
			Name: input.Name,
		}

		if input.Value != nil {
			output.Value = *input.Value
		}

		outputList = append(outputList, output)
	}

	originalSecureValues := make(map[string]string)
	for _, v := range originalList {
		if v.SecureValue != "" {
			originalSecureValues[v.Name] = v.SecureValue
		}
	}

	for i := range outputList {
		if v, exists := originalSecureValues[outputList[i].Name]; exists {
			outputList[i].SecureValue = v
		}
	}

	return outputList
}

func FlattenStorageAccountConfigurationModel(input *deploymentscripts.StorageAccountConfiguration, originalList []StorageAccountConfigurationModel) []StorageAccountConfigurationModel {
	var outputList []StorageAccountConfigurationModel
	if input == nil {
		return []StorageAccountConfigurationModel{}
	}

	output := StorageAccountConfigurationModel{}

	if input.StorageAccountName != nil {
		output.StorageAccountName = *input.StorageAccountName
	}

	if len(originalList) != 0 {
		output.StorageAccountKey = originalList[0].StorageAccountKey
	}

	return append(outputList, output)
}

func HashEnvironmentVariables(v any) int {
	var buf bytes.Buffer
	m := v.(map[string]any)
	fmt.Fprintf(&buf, "%s-", strings.ToLower(m["name"].(string)))
	return pluginsdk.HashString(buf.String())
}
