// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sdk

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

// lazySchema returns a function that builds the schema from arguments and attributes the first time it is called and returns the same schema after,
// so a provider process only builds the schemas of the resources it is used for. It panics if they do not combine, which the provider tests catch.
func lazySchema(resourceType string, arguments func() map[string]*schema.Schema, attributes func() map[string]*schema.Schema) func() map[string]*schema.Schema {
	return pluginsdk.SchemaOnFirstUse(func() map[string]*schema.Schema {
		s, err := combineSchema(arguments(), attributes())
		if err != nil {
			panic(fmt.Sprintf("building schema for %q: %+v", resourceType, err))
		}

		return *s
	})
}

// combineSchema combines the arguments (user-configurable) and attributes (read-only) schema fields
// into a canonical object - ensuring that each contains the relevant information
//
// whilst this may look overkill, this allows for simpler implementations in other tooling, for example
// when generating documentation
func combineSchema(arguments map[string]*schema.Schema, attributes map[string]*schema.Schema) (*map[string]*schema.Schema, error) {
	out := make(map[string]*schema.Schema)

	for k, v := range arguments {
		if _, alreadyExists := out[k]; alreadyExists {
			return nil, fmt.Errorf("%q already exists in the schema", k)
		}

		if v.Computed && (!v.Optional && !v.Required) {
			return nil, fmt.Errorf("%q is a Computed-only field - this should be specified as an Attribute", k)
		}

		out[k] = v
	}

	for k, v := range attributes {
		if _, alreadyExists := out[k]; alreadyExists {
			return nil, fmt.Errorf("%q already exists in the schema", k)
		}

		if v.Optional || v.Required {
			return nil, fmt.Errorf("%q is a user-specifyable field - this should be specified as an Argument", k)
		}

		// every attribute has to be computed
		v.Computed = true
		out[k] = v
	}

	return &out, nil
}

func runArgs(d *schema.ResourceData, meta any, logger Logger) ResourceMetaData {
	client := meta.(ClientProvider)
	return ResourceMetaData{
		Client:                   client,
		Logger:                   logger,
		ResourceData:             d,
		serializationDebugLogger: NullLogger{},
	}
}
