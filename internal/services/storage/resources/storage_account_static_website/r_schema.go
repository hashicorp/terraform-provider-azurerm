// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_account_static_website

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (a Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"storage_account_id": {
			Description:  "The ID of the Storage Account to set Static Website on.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: commonids.ValidateStorageAccountID,
		},

		"error_404_document": {
			Description:  "The absolute path to a custom webpage that should be used when a request is made which does not correspond to an existing file.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringIsNotEmpty,
			AtLeastOneOf: []string{"error_404_document", "index_document"},
		},

		"index_document": {
			Description: "The webpage that Azure Storage serves for requests to the root of a website or any subfolder. For example, index.html.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			ValidateFunc: validation.All(
				validation.StringDoesNotContainAny("/"),
				validation.StringLenBetween(3, 255),
			),
			AtLeastOneOf: []string{"error_404_document", "index_document"},
		},
	}
}

func (a Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}
