// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_factory_linked_custom_service

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/datafactory/2018-06-01/factories"
	"github.com/hashicorp/go-azure-sdk/resource-manager/datafactory/2018-06-01/linkedservices"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	datafactoryclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/datafactory/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceDataFactoryLinkedCustomServiceRead(d *pluginsdk.ResourceData, meta any) error {
	client := datafactoryclient.From(meta).LinkedServicesClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	// Older provider versions stored the static segment as `linkedservices`.
	id, err := linkedservices.ParseLinkedServiceIDInsensitively(d.Id())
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
	d.Set("data_factory_id", factories.NewFactoryID(subscriptionId, id.ResourceGroupName, id.FactoryName).ID())

	if resp.HttpResponse == nil || resp.HttpResponse.Body == nil {
		return fmt.Errorf("retrieving %s: response body was nil", id)
	}
	defer resp.HttpResponse.Body.Close()

	// The SDK restores the response body after decoding. Read it directly to
	// preserve additional_properties discarded by typed models for known service types.
	var payload struct {
		Properties map[string]*json.RawMessage `json:"properties"`
	}
	if err := json.NewDecoder(resp.HttpResponse.Body).Decode(&payload); err != nil {
		return fmt.Errorf("decoding properties for %s: %+v", id, err)
	}

	m := payload.Properties

	description := ""
	if v, ok := m["description"]; ok && v != nil {
		if err := json.Unmarshal(*v, &description); err != nil {
			return err
		}
	}
	delete(m, "description")
	d.Set("description", description)

	t := ""
	if v, ok := m["type"]; ok && v != nil {
		if err := json.Unmarshal(*v, &t); err != nil {
			return err
		}
	}
	delete(m, "type")
	d.Set("type", t)

	annotations := make([]any, 0)
	if v, ok := m["annotations"]; ok && v != nil {
		if err := json.Unmarshal(*v, &annotations); err != nil {
			return err
		}
	}
	delete(m, "annotations")
	d.Set("annotations", annotations)

	parameters := make(map[string]linkedservices.ParameterSpecification)
	if v, ok := m["parameters"]; ok && v != nil {
		if err := json.Unmarshal(*v, &parameters); err != nil {
			return err
		}
	}
	delete(m, "parameters")
	if err := d.Set("parameters", flattenLinkedServiceParameters(parameters)); err != nil {
		return fmt.Errorf("setting `parameters`: %+v", err)
	}

	var integrationRuntime *linkedservices.IntegrationRuntimeReference
	if v, ok := m["connectVia"]; ok && v != nil {
		integrationRuntime = &linkedservices.IntegrationRuntimeReference{}
		if err := json.Unmarshal(*v, &integrationRuntime); err != nil {
			return err
		}
	}
	delete(m, "connectVia")
	if err := d.Set("integration_runtime", flattenDataFactoryLinkedServiceIntegrationRuntimeV2(integrationRuntime)); err != nil {
		return fmt.Errorf("setting `integration_runtime`: %+v", err)
	}

	delete(m, "typeProperties")

	// set "additional_properties"
	additionalProperties := make(map[string]any)
	bytes, err := json.Marshal(m)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(bytes, &additionalProperties); err != nil {
		return err
	}
	d.Set("additional_properties", additionalProperties)

	return nil
}

func flattenDataFactoryLinkedServiceIntegrationRuntimeV2(input *linkedservices.IntegrationRuntimeReference) []any {
	if input == nil {
		return []any{}
	}

	return []any{
		map[string]any{
			"name":       input.ReferenceName,
			"parameters": pointer.From(input.Parameters),
		},
	}
}

func flattenLinkedServiceParameters(input map[string]linkedservices.ParameterSpecification) map[string]any {
	output := make(map[string]any)

	for k, v := range input {
		if v.DefaultValue == nil {
			continue
		}

		val, ok := (*v.DefaultValue).(string)
		if !ok {
			log.Printf("[DEBUG] Skipping parameter %q since it's not a string", k)
			continue
		}

		output[k] = val
	}

	return output
}
