// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard_grafana

import (
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-sdk/resource-manager/dashboard/2025-08-01/managedgrafanas"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func flattenSMTPConfigurationModel(input *managedgrafanas.Smtp, data *pluginsdk.ResourceData) []SMTPConfigurationModel {
	var outputList []SMTPConfigurationModel
	if input == nil || !pointer.From(input.Enabled) {
		return []SMTPConfigurationModel{}
	}

	var output SMTPConfigurationModel

	if input.Enabled != nil {
		output.SMTPEnabled = pointer.From(input.Enabled)
	}

	if input.FromAddress != nil {
		output.FromAddress = pointer.From(input.FromAddress)
	}

	if input.FromName != nil {
		output.FromName = pointer.From(input.FromName)
	}

	if input.Host != nil {
		output.Host = pointer.From(input.Host)
	}

	if input.SkipVerify != nil {
		output.SkipVerify = pointer.From(input.SkipVerify)
	}

	if input.User != nil {
		output.User = pointer.From(input.User)
	}

	if input.StartTLSPolicy != nil {
		output.StartTLSPolicy = pointer.FromEnum(input.StartTLSPolicy)
	}

	output.Password = data.Get("smtp.0.password").(string)

	return append(outputList, output)
}

func flattenAzureMonitorWorkspaceIntegrationModelArray(inputList *[]managedgrafanas.AzureMonitorWorkspaceIntegration) []AzureMonitorWorkspaceIntegrationModel {
	if inputList == nil {
		return []AzureMonitorWorkspaceIntegrationModel{}
	}

	outputList := make([]AzureMonitorWorkspaceIntegrationModel, 0, len(*inputList))
	for _, input := range *inputList {
		output := AzureMonitorWorkspaceIntegrationModel{}

		if input.AzureMonitorWorkspaceResourceId != nil {
			output.ResourceId = *input.AzureMonitorWorkspaceResourceId
		}

		outputList = append(outputList, output)
	}

	return outputList
}

func flattenLegacySystemAndUserAssignedMap(input *identity.LegacySystemAndUserAssignedMap) *[]any {
	if input == nil {
		return &[]any{}
	}

	identityValue := &identity.SystemOrUserAssignedMap{
		Type:        input.Type,
		PrincipalId: input.PrincipalId,
		TenantId:    input.TenantId,
		IdentityIds: input.IdentityIds,
	}

	output, err := identity.FlattenSystemOrUserAssignedMap(identityValue)
	if err != nil {
		return &[]any{}
	}
	return output
}

func flattenCsrfAlwaysCheck(input *managedgrafanas.Security) bool {
	if input == nil || input.CsrfAlwaysCheck == nil {
		return false
	}
	return *input.CsrfAlwaysCheck
}

func flattenSnapshotExternalEnabled(input *managedgrafanas.Snapshots) bool {
	if input == nil || input.ExternalEnabled == nil {
		return false
	}
	return pointer.From(input.ExternalEnabled)
}

func flattenUnifiedAlertingScreenshotsCaptureEnabled(input *managedgrafanas.UnifiedAlertingScreenshots) bool {
	if input == nil || input.CaptureEnabled == nil {
		return false
	}
	return pointer.From(input.CaptureEnabled)
}

func flattenUsersConfigurationModel(input *managedgrafanas.Users) []UsersConfigurationModel {
	if input == nil {
		return []UsersConfigurationModel{}
	}

	return []UsersConfigurationModel{
		{
			EditorsCanAdmin: pointer.From(input.EditorsCanAdmin),
			ViewersCanEdit:  pointer.From(input.ViewersCanEdit),
		},
	}
}
