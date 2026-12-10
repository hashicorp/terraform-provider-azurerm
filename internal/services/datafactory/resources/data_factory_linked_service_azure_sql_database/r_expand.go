// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_factory_linked_service_azure_sql_database

import (
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/datafactory/2018-06-01/linkedservices"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func expandConnectionString(d *pluginsdk.ResourceData) *any {
	if v, ok := d.GetOk("key_vault_connection_string"); ok {
		if ref := expandAzureKeyVaultSecretReference(v.([]any)); ref != nil {
			return pointer.To[any](*ref)
		}
	}

	if v, ok := d.GetOk("connection_string"); ok {
		if d.Get("use_managed_identity").(bool) {
			return pointer.To[any](v.(string))
		}

		return pointer.To[any](linkedservices.SecureString{
			Value: v.(string),
		})
	}

	return nil
}

func expandAuthentication(d *pluginsdk.ResourceData, props *linkedservices.AzureSqlDatabaseLinkedServiceTypeProperties) {
	tenantId := d.Get("tenant_id").(string)

	if d.Get("use_managed_identity").(bool) {
		props.Tenant = pointer.To[any](tenantId)
		props.ServicePrincipalId = nil
		props.ServicePrincipalKey = nil
		return
	}

	props.Tenant = nil
	if tenantId != "" {
		props.Tenant = pointer.To[any](tenantId)
	}

	props.ServicePrincipalId = pointer.To[any](d.Get("service_principal_id").(string))
	props.ServicePrincipalKey = linkedservices.SecureString{
		Value: d.Get("service_principal_key").(string),
	}
}

func expandAzureKeyVaultSecretReference(input []any) *linkedservices.AzureKeyVaultSecretReference {
	if len(input) == 0 || input[0] == nil {
		return nil
	}

	config := input[0].(map[string]any)

	return &linkedservices.AzureKeyVaultSecretReference{
		SecretName: config["secret_name"].(string),
		Store: linkedservices.LinkedServiceReference{
			Type:          linkedservices.TypeLinkedServiceReference,
			ReferenceName: config["linked_service_name"].(string),
		},
	}
}

func expandLinkedServiceParameters(input map[string]any) *map[string]linkedservices.ParameterSpecification {
	if len(input) == 0 {
		return nil
	}

	output := make(map[string]linkedservices.ParameterSpecification)

	for k, v := range input {
		output[k] = linkedservices.ParameterSpecification{
			Type:         linkedservices.ParameterTypeString,
			DefaultValue: pointer.To(v),
		}
	}

	return &output
}

func expandAnnotations(input []any) *[]any {
	if len(input) == 0 {
		return nil
	}

	return &input
}

func expandIntegrationRuntimeReference(input string) *linkedservices.IntegrationRuntimeReference {
	if input == "" {
		return nil
	}

	return &linkedservices.IntegrationRuntimeReference{
		Type:          linkedservices.IntegrationRuntimeReferenceTypeIntegrationRuntimeReference,
		ReferenceName: input,
	}
}

func expandCredentialReference(input string) *linkedservices.CredentialReference {
	if input == "" {
		return nil
	}

	return &linkedservices.CredentialReference{
		Type:          linkedservices.CredentialReferenceTypeCredentialReference,
		ReferenceName: input,
	}
}
