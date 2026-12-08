// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package app_configuration_key

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/Azure/go-autorest/autorest"
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/appconfiguration/2024-05-01/configurationstores"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	appconfigurationclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/appconfiguration/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/appconfiguration/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tags"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/jackofallops/kermit/sdk/appconfiguration/1.0/appconfiguration"
)

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

func (k DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"configuration_store_id": {
			Description:  "The ID of the App Configuration.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: configurationstores.ValidateConfigurationStoreID,
		},
		"key": {
			Description:  "The name of the App Configuration Key.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringIsNotWhiteSpace,
		},
		"label": {
			Description: "The label of the App Configuration Key.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Default:     "",
		},
	}
}

func (k DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"content_type": {
			Description: "The content type of the App Configuration Key.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
		"etag": {
			Description: "The ETag of the key.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
		"value": {
			Description: "The value of the App Configuration Key.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
		"locked": {
			Description: "Whether this App Configuration Key is locked to prevent changes.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},
		"type": {
			Description: "The type of the App Configuration Key.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
		"vault_key_reference": {
			Description: "The ID of the vault secret this App Configuration Key refers to, when `type` is `vault`.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
		"tags": commonschema.TagsDataSource(),
	}
}

func (k DataSource) ModelObject() any {
	return &KeyResourceModel{}
}

func (k DataSource) ResourceType() string {
	return "azurerm_app_configuration_key"
}

func (k DataSource) Description() string {
	return "Use this data source to access information about an existing Azure App Configuration Key."
}

func (k DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			var model KeyResourceModel
			if err := metadata.Decode(&model); err != nil {
				return err
			}

			configurationStoreId, err := configurationstores.ParseConfigurationStoreID(model.ConfigurationStoreId)
			if err != nil {
				return err
			}

			configurationStoreEndpoint, err := appconfigurationclient.From(metadata.Client).EndpointForConfigurationStore(ctx, *configurationStoreId)
			if err != nil {
				return fmt.Errorf("retrieving Endpoint for feature %q in %q: %+v", model.Key, *configurationStoreId, err)
			}

			client, err := appconfigurationclient.From(metadata.Client).DataPlaneClientWithEndpoint(*configurationStoreEndpoint)
			if err != nil {
				return err
			}

			nestedItemId, err := parse.NewNestedItemID(client.Endpoint, model.Key, model.Label)
			if err != nil {
				return err
			}

			kv, err := client.GetKeyValue(ctx, model.Key, model.Label, "", "", "", []appconfiguration.KeyValueFields{})
			if err != nil {
				if v, ok := errors.AsType[autorest.DetailedError](err); ok {
					if response.WasNotFound(v.Response) {
						return fmt.Errorf("key %s was not found", model.Key)
					}
				} else {
					return fmt.Errorf("while checking for key's %q existence: %+v", model.Key, err)
				}
				return fmt.Errorf("while checking for key's %q existence: %+v", model.Key, err)
			}

			if contentType := pointer.From(kv.ContentType); contentType != VaultKeyContentType {
				model.Type = KeyTypeKV
				model.ContentType = contentType
				model.Value = pointer.From(kv.Value)
			} else {
				var ref VaultKeyReference
				refBytes := []byte(pointer.From(kv.Value))
				if err := json.Unmarshal(refBytes, &ref); err != nil {
					return fmt.Errorf("while unmarshalling vault reference: %+v", err)
				}

				model.Type = KeyTypeVault
				model.VaultKeyReference = ref.URI
				model.ContentType = VaultKeyContentType
				model.Value = ref.URI
			}

			if kv.Locked != nil {
				model.Locked = *kv.Locked
			}
			model.Etag = pointer.From(kv.Etag)
			model.Tags = tags.Flatten(kv.Tags)

			metadata.SetID(nestedItemId)
			return metadata.Encode(&model)
		},
	}
}
