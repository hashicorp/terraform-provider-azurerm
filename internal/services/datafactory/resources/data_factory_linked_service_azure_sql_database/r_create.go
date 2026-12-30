// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_factory_linked_service_azure_sql_database

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/datafactory/2018-06-01/factories"
	"github.com/hashicorp/go-azure-sdk/resource-manager/datafactory/2018-06-01/linkedservices"
	"github.com/hashicorp/terraform-provider-azurerm/helpers/tf"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	datafactoryclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/datafactory/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/datafactory/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceDataFactoryLinkedServiceAzureSQLDatabaseCreate(d *pluginsdk.ResourceData, meta any) error {
	client := datafactoryclient.From(meta).LinkedServicesClient

	ctx, cancel := timeouts.ForCreate(meta, d)
	defer cancel()

	dataFactoryId, err := factories.ParseFactoryID(d.Get("data_factory_id").(string))
	if err != nil {
		return err
	}

	id := linkedservices.NewLinkedServiceID(dataFactoryId.SubscriptionId, dataFactoryId.ResourceGroupName, dataFactoryId.FactoryName, d.Get("name").(string))

	if !features.From(meta).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
		existing, err := client.Get(ctx, id, linkedservices.DefaultGetOperationOptions())
		if err != nil {
			if !response.WasNotFound(existing.HttpResponse) {
				return fmt.Errorf("checking for presence of existing %s: %+v", id, err)
			}
		}

		if !response.WasNotFound(existing.HttpResponse) {
			return tf.ImportAsExistsError("azurerm_data_factory_linked_service_azure_sql_database", id.ID())
		}
	}

	props := linkedservices.AzureSqlDatabaseLinkedServiceTypeProperties{
		ConnectionString: expandConnectionString(d),
		Credential:       expandCredentialReference(d.Get("credential_name").(string)),
		Password:         expandAzureKeyVaultSecretReference(d.Get("key_vault_password").([]any)),
	}

	expandAuthentication(d, &props)

	sql := linkedservices.AzureSqlDatabaseLinkedService{
		Annotations:    expandAnnotations(d.Get("annotations").([]any)),
		ConnectVia:     expandIntegrationRuntimeReference(d.Get("integration_runtime_name").(string)),
		Description:    pointer.To(d.Get("description").(string)),
		Parameters:     expandLinkedServiceParameters(d.Get("parameters").(map[string]any)),
		TypeProperties: props,
	}

	properties, err := helpers.ExpandLinkedServiceWithAdditionalProperties(sql, d.Get("additional_properties").(map[string]any))
	if err != nil {
		return fmt.Errorf("expanding `additional_properties`: %+v", err)
	}

	payload := linkedservices.LinkedServiceResource{
		Properties: properties,
	}

	if _, err := client.CreateOrUpdate(ctx, id, payload, linkedservices.DefaultCreateOrUpdateOperationOptions()); err != nil {
		return fmt.Errorf("creating %s: %+v", id, err)
	}

	d.SetId(id.ID())

	return resourceDataFactoryLinkedServiceAzureSQLDatabaseRead(d, meta)
}
