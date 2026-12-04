// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"maps"
	"net/http"
	"slices"

	"github.com/hashicorp/go-azure-sdk/resource-manager/datafactory/2018-06-01/linkedservices"
)

var linkedServiceModelledProperties = []string{
	"annotations",
	"connectVia",
	"description",
	"parameters",
	"type",
	"typeProperties",
}

func ExpandLinkedServiceWithAdditionalProperties(input linkedservices.LinkedService, additionalProperties map[string]any) (linkedservices.LinkedService, error) {
	if len(additionalProperties) == 0 {
		return input, nil
	}

	encoded, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("marshaling linked service: %+v", err)
	}

	values := make(map[string]any)
	if err := json.Unmarshal(encoded, &values); err != nil {
		return nil, fmt.Errorf("unmarshaling linked service: %+v", err)
	}

	maps.Copy(values, additionalProperties)

	return linkedservices.RawLinkedServiceImpl{
		Type:   input.LinkedService().Type,
		Values: values,
	}, nil
}

func GetLinkedServiceAdditionalProperties(input *http.Response) (map[string]any, error) {
	output := make(map[string]any)
	if input == nil || input.Body == nil {
		return output, nil
	}

	body, err := io.ReadAll(input.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %+v", err)
	}
	input.Body = io.NopCloser(bytes.NewReader(body))

	if len(body) == 0 {
		return output, nil
	}

	var resource struct {
		Properties map[string]any `json:"properties"`
	}

	if err := json.Unmarshal(body, &resource); err != nil {
		return nil, fmt.Errorf("unmarshaling response body: %+v", err)
	}

	for k, v := range resource.Properties {
		if slices.Contains(linkedServiceModelledProperties, k) {
			continue
		}

		output[k] = v
	}

	return output, nil
}

func FlattenLinkedServiceAdditionalProperties(input map[string]any) map[string]any {
	output := make(map[string]any)

	for k, v := range input {
		// Schema only supports strings so we'll filter anything that is not one to avoid panics
		val, ok := v.(string)
		if !ok {
			log.Printf("[DEBUG] Skipping additional property `%s` since it's not a string", k)
			continue
		}

		output[k] = val
	}

	return output
}
