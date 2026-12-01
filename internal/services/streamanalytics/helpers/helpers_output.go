// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"errors"
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/streamanalytics/2021-10-01-preview/outputs"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func SchemaStreamAnalyticsOutputSerialization() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Required: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"type": {
					Description: "The serialization format used for outgoing data streams.",
					Type:        pluginsdk.TypeString,
					Required:    true,
					ValidateFunc: validation.StringInSlice([]string{
						string(outputs.EventSerializationTypeAvro),
						string(outputs.EventSerializationTypeCsv),
						string(outputs.EventSerializationTypeJson),
						string(outputs.EventSerializationTypeParquet),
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
					ValidateFunc: validation.StringInSlice(outputs.PossibleValuesForEncoding(), false),
				},

				"format": {
					Description:  "The format of the JSON the output will be written in.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringInSlice(outputs.PossibleValuesForJsonOutputSerializationFormat(), false),
				},
			},
		},
	}
}

func ExpandStreamAnalyticsOutputSerialization(input []any) (outputs.Serialization, error) {
	v := input[0].(map[string]any)

	outputType := v["type"].(string)
	encoding := v["encoding"].(string)
	fieldDelimiter := v["field_delimiter"].(string)
	format := v["format"].(string)

	switch outputType {
	case string(outputs.EventSerializationTypeAvro):
		if encoding != "" {
			return nil, errors.New("`encoding` cannot be set when `type` is set to `Avro`")
		}
		if fieldDelimiter != "" {
			return nil, errors.New("`field_delimiter` cannot be set when `type` is set to `Avro`")
		}
		if format != "" {
			return nil, errors.New("`format` cannot be set when `type` is set to `Avro`")
		}
		var props any
		return outputs.AvroSerialization{
			Properties: &props,
		}, nil

	case string(outputs.EventSerializationTypeCsv):
		if encoding == "" {
			return nil, errors.New("`encoding` must be specified when `type` is set to `Csv`")
		}
		if fieldDelimiter == "" {
			return nil, errors.New("`field_delimiter` must be set when `type` is set to `Csv`")
		}
		if format != "" {
			return nil, errors.New("`format` cannot be set when `type` is set to `Csv`")
		}
		return outputs.CsvSerialization{
			Properties: &outputs.CsvSerializationProperties{
				Encoding:       pointer.ToEnum[outputs.Encoding](encoding),
				FieldDelimiter: pointer.To(fieldDelimiter),
			},
		}, nil

	case string(outputs.EventSerializationTypeJson):
		if encoding == "" {
			return nil, errors.New("`encoding` must be specified when `type` is set to `Json`")
		}
		if format == "" {
			return nil, errors.New("`format` must be specified when `type` is set to `Json`")
		}
		if fieldDelimiter != "" {
			return nil, errors.New("`field_delimiter` cannot be set when `type` is set to `Json`")
		}

		return outputs.JsonSerialization{
			Properties: &outputs.JsonSerializationProperties{
				Encoding: pointer.ToEnum[outputs.Encoding](encoding),
				Format:   pointer.ToEnum[outputs.JsonOutputSerializationFormat](format),
			},
		}, nil

	case string(outputs.EventSerializationTypeParquet):
		if encoding != "" {
			return nil, errors.New("`encoding` cannot be set when `type` is set to `Parquet`")
		}
		if fieldDelimiter != "" {
			return nil, errors.New("`field_delimiter` cannot be set when `type` is set to `Parquet`")
		}
		if format != "" {
			return nil, errors.New("`format` cannot be set when `type` is set to `Parquet`")
		}

		var props any
		return outputs.ParquetSerialization{
			Properties: &props,
		}, nil
	}

	return nil, fmt.Errorf("unsupported Output Type `%s`", outputType)
}

func FlattenStreamAnalyticsOutputSerialization(input outputs.Serialization) []any {
	var encoding string
	var outputType string
	var fieldDelimiter string
	var format string

	if _, ok := input.(outputs.AvroSerialization); ok {
		outputType = string(outputs.EventSerializationTypeAvro)
	}

	if csv, ok := input.(outputs.CsvSerialization); ok {
		if props := csv.Properties; props != nil {
			if props.Encoding != nil {
				encoding = string(*props.Encoding)
			}

			if props.FieldDelimiter != nil {
				fieldDelimiter = *props.FieldDelimiter
			}
		}

		outputType = string(outputs.EventSerializationTypeCsv)
	}

	if json, ok := input.(outputs.JsonSerialization); ok {
		if props := json.Properties; props != nil {
			if props.Encoding != nil {
				encoding = string(*props.Encoding)
			}
			if props.Format != nil {
				format = string(*props.Format)
			}
		}

		outputType = string(outputs.EventSerializationTypeJson)
	}

	if _, ok := input.(outputs.ParquetSerialization); ok {
		outputType = string(outputs.EventSerializationTypeParquet)
	}

	return []any{
		map[string]any{
			"encoding":        encoding,
			"type":            outputType,
			"format":          format,
			"field_delimiter": fieldDelimiter,
		},
	}
}
