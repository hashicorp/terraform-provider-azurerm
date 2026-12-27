// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_factory_linked_service_azure_sql_database

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/datafactory/2018-06-01/linkedservices"
	datafactoryclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/datafactory/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/datafactory/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceDataFactoryLinkedServiceAzureSQLDatabaseUpdate(d *pluginsdk.ResourceData, meta any) error {
	client := datafactoryclient.From(meta).LinkedServicesClient

	ctx, cancel := timeouts.ForUpdate(meta, d)
	defer cancel()

	id, err := linkedservices.ParseLinkedServiceID(d.Id())
	if err != nil {
		return err
	}

	existing, err := client.Get(ctx, *id, linkedservices.DefaultGetOperationOptions())
	if err != nil {
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	if existing.Model == nil {
		return fmt.Errorf("retrieving %s: `model` was nil", id)
	}

	props, ok := existing.Model.Properties.(linkedservices.AzureSqlDatabaseLinkedService)
	if !ok {
		return fmt.Errorf("retrieving %s: expected `AzureSqlDatabaseLinkedService`, received %T", id, existing.Model.Properties)
	}

	additionalProperties, err := helpers.GetLinkedServiceAdditionalProperties(existing.HttpResponse)
	if err != nil {
		return fmt.Errorf("retrieving `additional_properties` for %s: %+v", id, err)
	}

	typeProps := props.TypeProperties

	// the API masks secure strings so these are always sent from the config to avoid sending the masked values back.
	typeProps.ConnectionString = expandConnectionString(d)
	expandAuthentication(d, &typeProps)

	if d.HasChange("credential_name") {
		typeProps.Credential = expandCredentialReference(d.Get("credential_name").(string))
	}

	if d.HasChange("key_vault_password") {
		typeProps.Password = expandAzureKeyVaultSecretReference(d.Get("key_vault_password").([]any))
	}

	props.TypeProperties = typeProps

	if d.HasChange("annotations") {
		props.Annotations = expandAnnotations(d.Get("annotations").([]any))
	}

	if d.HasChange("description") {
		props.Description = pointer.To(d.Get("description").(string))
	}

	if d.HasChange("integration_runtime_name") {
		props.ConnectVia = expandIntegrationRuntimeReference(d.Get("integration_runtime_name").(string))
	}

	if d.HasChange("parameters") {
		props.Parameters = expandLinkedServiceParameters(d.Get("parameters").(map[string]any))
	}

	if d.HasChange("additional_properties") {
		additionalProperties = d.Get("additional_properties").(map[string]any)
	}

	properties, err := helpers.ExpandLinkedServiceWithAdditionalProperties(props, additionalProperties)
	if err != nil {
		return fmt.Errorf("expanding `additional_properties`: %+v", err)
	}

	payload := linkedservices.LinkedServiceResource{
		Properties: properties,
	}

	if _, err := client.CreateOrUpdate(ctx, *id, payload, linkedservices.DefaultCreateOrUpdateOperationOptions()); err != nil {
		return fmt.Errorf("updating %s: %+v", id, err)
	}

	return resourceDataFactoryLinkedServiceAzureSQLDatabaseRead(d, meta)
}
