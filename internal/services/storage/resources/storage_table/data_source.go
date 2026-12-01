// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_table

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	storageclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/jackofallops/giovanni/storage/2023-11-03/blob/accounts"
	"github.com/jackofallops/giovanni/storage/2023-11-03/table/tables"
)

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

type TableDataSourceModel struct {
	Name              string     `tfschema:"name"`
	StorageAccountId  string     `tfschema:"storage_account_id"`
	ACL               []ACLModel `tfschema:"acl"`
	Id                string     `tfschema:"id"`
	ResourceManagerId string     `tfschema:"resource_manager_id"`
}

type ACLModel struct {
	Id           string              `tfschema:"id"`
	AccessPolicy []AccessPolicyModel `tfschema:"access_policy"`
}

type AccessPolicyModel struct {
	Start       string `tfschema:"start"`
	Expiry      string `tfschema:"expiry"`
	Permissions string `tfschema:"permissions"`
}

func (k DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the Table.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validate.StorageTableName,
		},

		"storage_account_id": {
			Description:  "The ID of the Storage Account where the Table exists.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: commonids.ValidateStorageAccountID,
		},
	}
}

func (k DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"acl": {
			Description: "A mapping of ACLs for this Table.",
			Type:        pluginsdk.TypeSet,
			Computed:    true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"id": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
					"access_policy": {
						Type:     pluginsdk.TypeList,
						Computed: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"start": {
									Type:     pluginsdk.TypeString,
									Computed: true,
								},
								"expiry": {
									Type:     pluginsdk.TypeString,
									Computed: true,
								},
								"permissions": {
									Type:     pluginsdk.TypeString,
									Computed: true,
								},
							},
						},
					},
				},
			},
		},

		"id": {
			Description: "The ID of the Storage Table.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"resource_manager_id": {
			Description: "The Resource Manager ID of this Storage Table.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}

func (k DataSource) ModelObject() any {
	return &TableDataSourceModel{}
}

func (k DataSource) ResourceType() string {
	return "azurerm_storage_table"
}

func (k DataSource) Description() string {
	return "Use this data source to access information about an existing Storage Table."
}

func (k DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,

		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			var model TableDataSourceModel
			if err := metadata.Decode(&model); err != nil {
				return fmt.Errorf("decoding %+v", err)
			}

			storageClient := storageclient.From(metadata.Client)

			var accountName string
			var account *storageclient.AccountDetails
			var err error

			storageAccountId, err := commonids.ParseStorageAccountID(model.StorageAccountId)
			if err != nil {
				return err
			}
			accountName = storageAccountId.StorageAccountName
			account, err = storageClient.GetAccount(ctx, *storageAccountId)
			if err != nil {
				return fmt.Errorf("retrieving Storage Account `%s` for Table `%s`: %+v", accountName, model.Name, err)
			}

			if account == nil {
				return fmt.Errorf("locating Storage Account `%s` for Table `%s`", accountName, model.Name)
			}

			// Determine the table endpoint, so we can build a data plane ID
			endpoint, err := account.DataPlaneEndpoint(storageclient.EndpointTypeTable)
			if err != nil {
				return fmt.Errorf("determining Table endpoint: %+v", err)
			}

			// Parse the table endpoint as a data plane account ID
			accountId, err := accounts.ParseAccountID(*endpoint, storageClient.StorageDomainSuffix)
			if err != nil {
				return err
			}

			id := tables.NewTableID(*accountId, model.Name)

			aclClient, err := storageClient.TablesDataPlaneClient(ctx, *account, storageClient.DataPlaneOperationSupportingAnyAuthMethod())
			if err != nil {
				return fmt.Errorf("building Tables Client: %+v", err)
			}

			acls, err := aclClient.GetACLs(ctx, model.Name)
			if err != nil {
				return fmt.Errorf("retrieving ACLs for %s: %+v", id, err)
			}

			model.ACL = flattenStorageTableACLsWithMetadata(acls)

			resourceManagerId := parse.NewStorageTableResourceManagerID(account.StorageAccountId.SubscriptionId, account.StorageAccountId.ResourceGroupName, account.StorageAccountId.StorageAccountName, "default", model.Name)
			model.ResourceManagerId = resourceManagerId.ID()

			metadata.SetID(resourceManagerId)

			return metadata.Encode(&model)
		},
	}
}

func flattenStorageTableACLsWithMetadata(acls *[]tables.SignedIdentifier) []ACLModel {
	if acls == nil {
		return []ACLModel{}
	}

	output := make([]ACLModel, 0, len(*acls))
	for _, acl := range *acls {
		var accessPolicies []AccessPolicyModel
		for _, policy := range []tables.AccessPolicy{acl.AccessPolicy} {
			accessPolicies = append(accessPolicies, AccessPolicyModel{
				Start:       policy.Start,
				Expiry:      policy.Expiry,
				Permissions: policy.Permission,
			})
		}

		output = append(output, ACLModel{
			Id:           acl.Id,
			AccessPolicy: accessPolicies,
		})
	}

	return output
}
