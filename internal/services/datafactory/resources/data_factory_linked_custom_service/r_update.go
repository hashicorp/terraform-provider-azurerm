// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_factory_linked_custom_service

import (
	"encoding/json"
	"fmt"
	"maps"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/datafactory/2018-06-01/factories"
	"github.com/hashicorp/go-azure-sdk/resource-manager/datafactory/2018-06-01/linkedservices"
	"github.com/hashicorp/terraform-provider-azurerm/helpers/tf"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	datafactoryclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/datafactory/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceDataFactoryLinkedCustomServiceCreateUpdate(d *pluginsdk.ResourceData, meta any) error {
	client := datafactoryclient.From(meta).LinkedServicesClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForCreateUpdate(meta, d)
	defer cancel()

	dataFactoryId, err := factories.ParseFactoryID(d.Get("data_factory_id").(string))
	if err != nil {
		return err
	}

	id := linkedservices.NewLinkedServiceID(subscriptionId, dataFactoryId.ResourceGroupName, dataFactoryId.FactoryName, d.Get("name").(string))
	if d.IsNewResource() {
		if !features.From(meta).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
			existing, err := client.Get(ctx, id, linkedservices.DefaultGetOperationOptions())
			if err != nil {
				if !response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("checking for presence of existing %s: %+v", id, err)
				}
			}
			if !response.WasNotFound(existing.HttpResponse) {
				return tf.ImportAsExistsError("azurerm_data_factory_linked_custom_service", id.ID())
			}
		}
	}

	props := map[string]any{
		"type": d.Get("type").(string),
	}

	if v := expandDataFactoryLinkedServiceIntegrationRuntimeV2(d.Get("integration_runtime").([]any)); v != nil {
		props["connectVia"] = v
	}

	jsonDataStr := fmt.Sprintf(`{ "typeProperties": %s }`, d.Get("type_properties_json").(string))
	if err = json.Unmarshal([]byte(jsonDataStr), &props); err != nil {
		return err
	}

	if v, ok := d.GetOk("description"); ok {
		props["description"] = v.(string)
	}

	if v, ok := d.GetOk("parameters"); ok {
		props["parameters"] = expandLinkedServiceParameters(v.(map[string]any))
	}

	if v, ok := d.GetOk("annotations"); ok {
		props["annotations"] = v.([]any)
	}

	additionalProperties := d.Get("additional_properties").(map[string]any)
	maps.Copy(props, additionalProperties)

	// Preserve custom properties that the SDK's typed linked service models do not expose.
	linkedService := linkedservices.LinkedServiceResource{
		Properties: linkedservices.RawLinkedServiceImpl{
			Type:   d.Get("type").(string),
			Values: props,
		},
	}

	if _, err := client.CreateOrUpdate(ctx, id, linkedService, linkedservices.DefaultCreateOrUpdateOperationOptions()); err != nil {
		return fmt.Errorf("creating/updating %s: %+v", id, err)
	}

	if d.IsNewResource() {
		d.SetId(id.ID())
	}

	return resourceDataFactoryLinkedCustomServiceRead(d, meta)
}

func expandDataFactoryLinkedServiceIntegrationRuntimeV2(input []any) *linkedservices.IntegrationRuntimeReference {
	if len(input) == 0 || input[0] == nil {
		return nil
	}

	v := input[0].(map[string]any)
	return &linkedservices.IntegrationRuntimeReference{
		ReferenceName: v["name"].(string),
		Type:          linkedservices.IntegrationRuntimeReferenceTypeIntegrationRuntimeReference,
		Parameters:    pointer.To(v["parameters"].(map[string]any)),
	}
}

func expandLinkedServiceParameters(input map[string]any) map[string]linkedservices.ParameterSpecification {
	output := make(map[string]linkedservices.ParameterSpecification)

	for k, v := range input {
		output[k] = linkedservices.ParameterSpecification{
			Type:         linkedservices.ParameterTypeString,
			DefaultValue: pointer.To(any(v.(string))),
		}
	}

	return output
}
