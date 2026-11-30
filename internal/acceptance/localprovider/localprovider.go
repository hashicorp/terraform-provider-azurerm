// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// Package localprovider gives the acceptance tests the provider built from this code, in one of two ways. By default the provider runs inside
// the test, as it always has. Built with the `externalprovider` tag it runs as its own program that Terraform starts, so a test no longer has
// to be built with the whole provider, which makes each test far smaller and quicker to build.
//
// The tag is not for a test being debugged, whose breakpoints would be in another program, nor for one recording with VCR.
package localprovider

import (
	"encoding/json"
	"io"

	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/echoprovider"
)

// Version is the version the provider built from this code is given, so a test config can never mistake a release for it.
const Version = "99.0.0"

// EchoFactories returns the `echo` provider, which the tests of ephemeral resources use to read back what one returned.
func EchoFactories() map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"echo": echoprovider.NewProviderServer(),
	}
}

// schemaBlock is as much of a schema as the tests ask about: which arguments can be set and which blocks there are.
type schemaBlock struct {
	Arguments []string               `json:"arguments,omitempty"`
	Blocks    map[string]schemaBlock `json:"blocks,omitempty"`
}

type schemaSummary struct {
	Provider    schemaBlock            `json:"provider"`
	Resources   map[string]schemaBlock `json:"resources"`
	DataSources map[string]schemaBlock `json:"data_sources"`
}

// WriteSchema writes a summary of the provider's schema, for ReadSchema to read back when the provider is its own program.
func WriteSchema(w io.Writer, schema *tfprotov5.GetProviderSchemaResponse) error {
	summary := schemaSummary{
		Resources:   make(map[string]schemaBlock, len(schema.ResourceSchemas)),
		DataSources: make(map[string]schemaBlock, len(schema.DataSourceSchemas)),
	}

	if schema.Provider != nil {
		summary.Provider = summarise(schema.Provider.Block)
	}

	for name, s := range schema.ResourceSchemas {
		summary.Resources[name] = summarise(s.Block)
	}

	for name, s := range schema.DataSourceSchemas {
		summary.DataSources[name] = summarise(s.Block)
	}

	return json.NewEncoder(w).Encode(summary)
}

func summarise(block *tfprotov5.SchemaBlock) schemaBlock {
	result := schemaBlock{}
	if block == nil {
		return result
	}

	for _, a := range block.Attributes {
		if a.Required || a.Optional {
			result.Arguments = append(result.Arguments, a.Name)
		}
	}

	for _, b := range block.BlockTypes {
		if result.Blocks == nil {
			result.Blocks = make(map[string]schemaBlock, len(block.BlockTypes))
		}

		result.Blocks[b.TypeName] = summarise(b.Block)
	}

	return result
}
