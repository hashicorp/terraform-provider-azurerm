// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package pluginsdk

import (
	"bytes"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type Schema = schema.Schema

const (
	TypeInvalid = schema.TypeInvalid
	TypeBool    = schema.TypeBool
	TypeInt     = schema.TypeInt
	TypeFloat   = schema.TypeFloat
	TypeString  = schema.TypeString
	TypeList    = schema.TypeList
	TypeMap     = schema.TypeMap
	TypeSet     = schema.TypeSet
)

const (
	SchemaConfigModeAuto  = schema.SchemaConfigModeAuto
	SchemaConfigModeAttr  = schema.SchemaConfigModeAttr
	SchemaConfigModeBlock = schema.SchemaConfigModeBlock
)

// SerializeResourceForHash is a wrapper around schema.SerializeResourceForHash.
// This is the default set implementation used when a set's element type is a full resource
// and a custom hash function is not provided.
func SerializeResourceForHash(buf *bytes.Buffer, val any, valResource *Resource) {
	schema.SerializeResourceForHash(buf, val, valResource)
}

// SerializeValueForHash is a wrapper around schema.SerializeValueForHash.
// This is the default set implementation used when a set's element type is a schema (not a resource)
// and a custom hash function is not provided.
func SerializeValueForHash(buf *bytes.Buffer, val any, valSchema *Schema) {
	schema.SerializeValueForHash(buf, val, valSchema)
}
