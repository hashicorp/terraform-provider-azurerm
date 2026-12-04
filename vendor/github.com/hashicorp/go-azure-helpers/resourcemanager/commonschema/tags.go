// Copyright IBM Corp. 2018, 2025
// SPDX-License-Identifier: MPL-2.0

package commonschema

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TagsDataSource() *schema.Schema {
	return &schema.Schema{
		Description: "A mapping of tags assigned to the resource.",
		Type:        schema.TypeMap,
		Computed:    true,
		Elem: &schema.Schema{
			Type: schema.TypeString,
		},
	}
}

func TagsForceNew() *schema.Schema {
	return &schema.Schema{
		Description:  "A mapping of tags which should be assigned to the resource.",
		Type:         schema.TypeMap,
		Optional:     true,
		ForceNew:     true,
		ValidateFunc: tags.Validate,
		Elem: &schema.Schema{
			Type: schema.TypeString,
		},
	}
}

func Tags() *schema.Schema {
	return &schema.Schema{
		Description:  "A mapping of tags which should be assigned to the resource.",
		Type:         schema.TypeMap,
		Optional:     true,
		ValidateFunc: tags.Validate,
		Elem: &schema.Schema{
			Type: schema.TypeString,
		},
	}
}

func TagsWithMaximumElements(m int) *schema.Schema {
	return &schema.Schema{
		Description:  "A mapping of tags which should be assigned to the resource.",
		Type:         schema.TypeMap,
		Optional:     true,
		ValidateFunc: tags.ValidateWithMaximumElements(m),
		Elem: &schema.Schema{
			Type: schema.TypeString,
		},
	}
}

func TagsWithLowerCaseKeys() *schema.Schema {
	return &schema.Schema{
		Description:  "A mapping of tags which should be assigned to the resource.",
		Type:         schema.TypeMap,
		Optional:     true,
		ValidateFunc: tags.ValidateHasLowerCaseKeys,
		Elem: &schema.Schema{
			Type: schema.TypeString,
		},
	}
}

func TagsAll() *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeMap,
		Computed:    true,
		Optional:    true,
		Elem: &schema.Schema{
			Type: schema.TypeString,
		},
		Description: "A map of all tags applied to the resource, including default tags from the provider.",
	}
}
