// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"errors"
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/streamanalytics/2020-03-01/inputs"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func SchemaStreamAnalyticsStreamInputSerialization() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Required: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"type": {
					Description: "The serialization format to use.",
					Type:        pluginsdk.TypeString,
					Required:    true,
					ValidateFunc: validation.StringInSlice([]string{
						string(inputs.EventSerializationTypeAvro),
						string(inputs.EventSerializationTypeCsv),
						string(inputs.EventSerializationTypeJson),
					}, false),
				},

				"field_delimiter": {
					Description: "The delimiter that will be used to separate comma-separated value (CSV) records.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					ValidateFunc: validation.StringInSlice([]string{
						" ",
						",",
						"	",
						"|",
						";",
					}, false),
				},

				"encoding": {
					Description:  "The encoding of the incoming data in the case of input and the encoding of outgoing data in the case of output. It currently can only be set to `UTF8`.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringInSlice(inputs.PossibleValuesForEncoding(), false),
				},
			},
		},
	}
}

func ExpandStreamAnalyticsStreamInputSerialization(input []any) (inputs.Serialization, error) {
	v := input[0].(map[string]any)

	inputType := v["type"].(string)
	encoding := v["encoding"].(string)
	fieldDelimiter := v["field_delimiter"].(string)

	var props any

	switch inputType {
	case string(inputs.EventSerializationTypeAvro):
		return inputs.AvroSerialization{
			Properties: &props,
		}, nil

	case string(inputs.EventSerializationTypeCsv):
		if encoding == "" {
			return nil, errors.New("`encoding` must be specified when `type` is set to `Csv`")
		}
		if fieldDelimiter == "" {
			return nil, errors.New("`field_delimiter` must be set when `type` is set to `Csv`")
		}
		return inputs.CsvSerialization{
			Properties: &inputs.CsvSerializationProperties{
				Encoding:       pointer.ToEnum[inputs.Encoding](encoding),
				FieldDelimiter: pointer.To(fieldDelimiter),
			},
		}, nil

	case string(inputs.EventSerializationTypeJson):
		if encoding == "" {
			return nil, errors.New("`encoding` must be specified when `type` is set to `Json`")
		}

		return inputs.JsonSerialization{
			Properties: &inputs.JsonSerializationProperties{
				Encoding: pointer.ToEnum[inputs.Encoding](encoding),
			},
		}, nil
	}

	return nil, fmt.Errorf("unsupported Input Type `%s`", inputType)
}

func FlattenStreamAnalyticsStreamInputSerialization(input inputs.Serialization) []any {
	var encoding string
	var fieldDelimiter string
	var inputType string

	if _, ok := input.(inputs.AvroSerialization); ok {
		inputType = string(inputs.EventSerializationTypeAvro)
	}

	if csv, ok := input.(inputs.CsvSerialization); ok {
		if props := csv.Properties; props != nil {
			if v := props.Encoding; v != nil {
				encoding = string(*v)
			}

			if v := props.FieldDelimiter; v != nil {
				fieldDelimiter = *v
			}
		}

		inputType = string(inputs.EventSerializationTypeCsv)
	}

	if json, ok := input.(inputs.JsonSerialization); ok {
		if props := json.Properties; props != nil {
			if v := props.Encoding; v != nil {
				encoding = string(*v)
			}
		}

		inputType = string(inputs.EventSerializationTypeJson)
	}

	return []any{
		map[string]any{
			"encoding":        encoding,
			"type":            inputType,
			"field_delimiter": fieldDelimiter,
		},
	}
}
