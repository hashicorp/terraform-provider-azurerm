// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package app_configuration_keys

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
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/jackofallops/kermit/sdk/appconfiguration/1.0/appconfiguration"
)

type VaultKeyReference struct {
	URI string `json:"uri"`
}

const (
	KeyTypeVault        = "vault"
	KeyTypeKV           = "kv"
	VaultKeyContentType = "application/vnd.microsoft.appconfig.keyvaultref+json;charset=utf-8"
)

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

type KeyDataSourceModel struct {
	Key               string         `tfschema:"key"`
	ContentType       string         `tfschema:"content_type"`
	Etag              string         `tfschema:"etag"`
	Label             string         `tfschema:"label"`
	Value             string         `tfschema:"value"`
	Locked            bool           `tfschema:"locked"`
	Tags              map[string]any `tfschema:"tags"`
	Type              string         `tfschema:"type"`
	VaultKeyReference string         `tfschema:"vault_key_reference"`
}

type KeysDataSourceModel struct {
	ConfigurationStoreId string               `tfschema:"configuration_store_id"`
	Key                  string               `tfschema:"key"`
	Label                string               `tfschema:"label"`
	Items                []KeyDataSourceModel `tfschema:"items"`
}

func (k DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"configuration_store_id": {
			Description:  "The ID of the App Configuration.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: configurationstores.ValidateConfigurationStoreID,
		},
		"key": {
			Description: "The name of the App Configuration Keys to look up.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Default:     "",
		},
		"label": {
			Description: "The label of the App Configuration Keys tp look up.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Default:     "",
		},
	}
}

func (k DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"items": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"key": {
						Description: "The name of the App Configuration Key.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
					"label": {
						Description: "The label of the App Configuration Key.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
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
						Description: "Whether the App Configuration Key is locked to prevent changes.",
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
				},
			},
		},
	}
}

func (k DataSource) ModelObject() any {
	return &KeysDataSourceModel{}
}

func (k DataSource) ResourceType() string {
	return "azurerm_app_configuration_keys"
}

func (k DataSource) Description() string {
	return "Use this data source to access information about existing Azure App Configuration Keys."
}

func (k DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			var model KeysDataSourceModel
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

			// @favoretti: API returns pagination nextLink (Link header) without complete URI, only path:
			// Link: "</kv?somepath...>; rel=next;"
			// whereas the client expects a complete URI to be present and therefore fails to fetch all results if
			// store contains more than 100 entries
			client, err := appconfigurationclient.From(metadata.Client).LinkWorkaroundDataPlaneClientWithEndpoint(*configurationStoreEndpoint)
			if err != nil {
				return err
			}

			nestedItemId, err := parse.NewNestedItemID(*configurationStoreEndpoint, model.Key, model.Label)
			if err != nil {
				return err
			}

			iter, err := client.GetKeyValuesComplete(ctx, model.Key, model.Label, "", "", []appconfiguration.KeyValueFields{})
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

			for iter.NotDone() {
				kv := iter.Value()
				var krmodel KeyDataSourceModel
				krmodel.Key = pointer.From(kv.Key)
				krmodel.Label = pointer.From(kv.Label)
				if contentType := pointer.From(kv.ContentType); contentType != VaultKeyContentType {
					krmodel.Type = KeyTypeKV
					krmodel.ContentType = contentType
					krmodel.Value = pointer.From(kv.Value)
				} else {
					var ref VaultKeyReference
					refBytes := []byte(pointer.From(kv.Value))
					if err := json.Unmarshal(refBytes, &ref); err != nil {
						return fmt.Errorf("while unmarshalling vault reference: %+v", err)
					}

					krmodel.Type = KeyTypeVault
					krmodel.VaultKeyReference = ref.URI
					krmodel.ContentType = VaultKeyContentType
					krmodel.Value = ref.URI
				}

				if kv.Locked != nil {
					krmodel.Locked = *kv.Locked
				}
				krmodel.Etag = pointer.From(kv.Etag)

				model.Items = append(model.Items, krmodel)
				if err := iter.NextWithContext(ctx); err != nil {
					return fmt.Errorf("fetching keys for %q: %+v", nestedItemId, err)
				}
			}
			metadata.SetID(nestedItemId)
			return metadata.Encode(&model)
		},
	}
}
