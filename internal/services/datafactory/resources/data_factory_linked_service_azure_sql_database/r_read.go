// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_factory_linked_service_azure_sql_database

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/datafactory/2018-06-01/factories"
	"github.com/hashicorp/go-azure-sdk/resource-manager/datafactory/2018-06-01/linkedservices"
	datafactoryclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/datafactory/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/datafactory/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceDataFactoryLinkedServiceAzureSQLDatabaseRead(d *pluginsdk.ResourceData, meta any) error {
	client := datafactoryclient.From(meta).LinkedServicesClient

	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id, err := linkedservices.ParseLinkedServiceID(d.Id())
	if err != nil {
		return err
	}

	resp, err := client.Get(ctx, *id, linkedservices.DefaultGetOperationOptions())
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			d.SetId("")
			return nil
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.Set("name", id.LinkedServiceName)
	d.Set("data_factory_id", factories.NewFactoryID(id.SubscriptionId, id.ResourceGroupName, id.FactoryName).ID())

	if model := resp.Model; model != nil {
		props, ok := model.Properties.(linkedservices.AzureSqlDatabaseLinkedService)
		if !ok {
			return fmt.Errorf("classifying %s: expected `AzureSqlDatabaseLinkedService`, received %T", id, model.Properties)
		}

		d.Set("description", pointer.From(props.Description))

		additionalProperties, err := helpers.GetLinkedServiceAdditionalProperties(resp.HttpResponse)
		if err != nil {
			return fmt.Errorf("retrieving `additional_properties` for %s: %+v", id, err)
		}

		if err := d.Set("additional_properties", helpers.FlattenLinkedServiceAdditionalProperties(additionalProperties)); err != nil {
			return fmt.Errorf("setting `additional_properties`: %+v", err)
		}

		if err := d.Set("annotations", helpers.FlattenDataFactoryAnnotations(props.Annotations)); err != nil {
			return fmt.Errorf("setting `annotations`: %+v", err)
		}

		if err := d.Set("parameters", flattenLinkedServiceParameters(props.Parameters)); err != nil {
			return fmt.Errorf("setting `parameters`: %+v", err)
		}

		integrationRuntimeName := ""
		if connectVia := props.ConnectVia; connectVia != nil {
			integrationRuntimeName = connectVia.ReferenceName
		}
		d.Set("integration_runtime_name", integrationRuntimeName)

		typeProps := props.TypeProperties

		if tenant, ok := pointer.From(typeProps.Tenant).(string); ok {
			d.Set("tenant_id", tenant)
		}

		if typeProps.ServicePrincipalId != nil {
			servicePrincipalId, _ := pointer.From(typeProps.ServicePrincipalId).(string)
			d.Set("service_principal_id", servicePrincipalId)
			d.Set("use_managed_identity", false)
		} else {
			d.Set("use_managed_identity", true)
		}

		if connectionString, ok := pointer.From(typeProps.ConnectionString).(map[string]any); ok {
			if connectionString["type"] != string(helpers.SecretTypeSecureString) {
				if err := d.Set("key_vault_connection_string", helpers.FlattenAzureKeyVaultConnectionString(connectionString)); err != nil {
					return fmt.Errorf("setting `key_vault_connection_string`: %+v", err)
				}
			}
		}

		if err := d.Set("key_vault_password", flattenAzureKeyVaultSecretReference(typeProps.Password)); err != nil {
			return fmt.Errorf("setting `key_vault_password`: %+v", err)
		}

		credentialName := ""
		if credential := typeProps.Credential; credential != nil {
			credentialName = credential.ReferenceName
		}
		d.Set("credential_name", credentialName)
	}

	return nil
}
