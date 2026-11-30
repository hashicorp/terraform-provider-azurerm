// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_table_entities

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/storage/2025-06-01/tables"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	storageAccountHelper "github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/jackofallops/giovanni/storage/2023-11-03/table/entities"
)

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

type TableEntitiesDataSourceModel struct {
	StorageTableId string                       `tfschema:"storage_table_id"`
	Filter         string                       `tfschema:"filter"`
	Select         []string                     `tfschema:"select"`
	Items          []TableEntityDataSourceModel `tfschema:"items"`
}

type TableEntityDataSourceModel struct {
	PartitionKey string         `tfschema:"partition_key"`
	RowKey       string         `tfschema:"row_key"`
	Properties   map[string]any `tfschema:"properties"`
}

func (k DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"storage_table_id": {
			Description:  "The Storage Table ID where the entities exist.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: tables.ValidateTableID,
		},

		"filter": {
			Description:  "The filter used to retrieve the entities.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"select": {
			Description: "A list of properties to select from the returned Storage Table Entities.",
			Type:        pluginsdk.TypeList,
			Optional:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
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
					"partition_key": {
						Description: "Partition Key of the Entity.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"row_key": {
						Description: "Row Key of the Entity.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"properties": {
						Description: "A map of any additional properties in key-value format.",
						Type:        pluginsdk.TypeMap,
						Computed:    true,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},
				},
			},
		},
	}
}

func (k DataSource) ModelObject() any {
	return &TableEntitiesDataSourceModel{}
}

func (k DataSource) ResourceType() string {
	return "azurerm_storage_table_entities"
}

func (k DataSource) Description() string {
	return "Use this data source to access information about an existing Storage Table Entity."
}

func (k DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			var model TableEntitiesDataSourceModel
			if err := metadata.Decode(&model); err != nil {
				return err
			}

			storageClient := storageAccountHelper.From(metadata.Client)

			var tableName string
			var accountName string
			var account *storageAccountHelper.AccountDetails
			var err error

			storageTableId, err := tables.ParseTableID(model.StorageTableId)
			if err != nil {
				return err
			}
			tableName = storageTableId.TableName
			accountName = storageTableId.StorageAccountName
			storageAccountId := commonids.NewStorageAccountID(storageTableId.SubscriptionId, storageTableId.ResourceGroupName, storageTableId.StorageAccountName)
			account, err = storageClient.GetAccount(ctx, storageAccountId)
			if err != nil {
				return fmt.Errorf("retrieving Account %q for Table %q: %v", accountName, tableName, err)
			}

			if account == nil {
				return fmt.Errorf("the parent Storage Account %s was not found", accountName)
			}

			client, err := storageClient.TableEntityDataPlaneClient(ctx, *account, storageClient.DataPlaneOperationSupportingAnyAuthMethod())
			if err != nil {
				return fmt.Errorf("building Table Entity Client for %s: %+v", account.StorageAccountId, err)
			}

			input := entities.QueryEntitiesInput{
				Filter:        &model.Filter,
				MetaDataLevel: entities.MinimalMetaData,
			}

			if model.Select != nil {
				model.Select = append(model.Select, "RowKey", "PartitionKey")
				input.PropertyNamesToSelect = &model.Select
			}

			result, err := client.Query(ctx, tableName, input)
			if err != nil {
				return fmt.Errorf("retrieving Entities (Filter %q) (Table %q in %s): %+v", model.Filter, tableName, account.StorageAccountId, err)
			}

			var flattenedEntities []TableEntityDataSourceModel
			for _, entity := range result.Entities {
				flattenedEntity := flattenEntityWithMetadata(entity)
				if len(flattenedEntity.Properties) == 0 {
					// if we use selector, we get empty objects back, skip them
					continue
				}
				flattenedEntities = append(flattenedEntities, flattenedEntity)
			}
			model.Items = flattenedEntities
			metadata.SetID(parse.NewStorageTableEntitiesId(accountName, storageClient.StorageDomainSuffix, tableName, model.Filter))

			return metadata.Encode(&model)
		},
	}
}

// The api returns extra information that we already have. We'll remove it here before setting it in state.
func flattenEntityWithMetadata(entity map[string]any) TableEntityDataSourceModel {
	delete(entity, "Timestamp")

	result := TableEntityDataSourceModel{}

	properties := map[string]any{}
	for k, v := range entity {
		if k == "PartitionKey" {
			result.PartitionKey = v.(string)
			continue
		}

		if k == "RowKey" {
			result.RowKey = v.(string)
			continue
		}
		// skip ODATA annotation returned with fullmetadata
		if strings.HasPrefix(k, "odata.") || strings.HasSuffix(k, "@odata.type") {
			continue
		}
		if dtype, ok := entity[k+"@odata.type"]; ok {
			switch dtype {
			case "Edm.Boolean":
				properties[k] = fmt.Sprint(v)
			case "Edm.Double":
				properties[k] = fmt.Sprintf("%f", v)
			case "Edm.Int32", "Edm.Int64":
				// `v` returned as string for int 64
				properties[k] = fmt.Sprint(v)
			case "Edm.String":
				properties[k] = v
			default:
				log.Printf("[WARN] key %q with unexpected @odata.type %q", k, dtype)
				continue
			}

			properties[k+"@odata.type"] = dtype
		} else {
			// special handling for property types that do not require the annotation to be present
			// https://learn.microsoft.com/rest/api/storageservices/payload-format-for-table-service-operations#property-types-in-a-json-feed
			switch c := v.(type) {
			case bool:
				properties[k] = fmt.Sprint(v)
				properties[k+"@odata.type"] = "Edm.Boolean"
			case float64:
				f64 := v.(float64)
				if v == float64(int64(f64)) {
					properties[k] = strconv.FormatInt(int64(f64), 10)
					properties[k+"@odata.type"] = "Edm.Int32"
				} else {
					// fmt.Sprintf("%f", v) will return `123.123000` for `123.123`, have to use fmt.Sprint
					properties[k] = fmt.Sprint(v)
					properties[k+"@odata.type"] = "Edm.Double"
				}
			case string:
				properties[k] = v
			default:
				log.Printf("[WARN] key %q with unexpected type %T", k, c)
			}
		}
	}
	result.Properties = properties

	return result
}
