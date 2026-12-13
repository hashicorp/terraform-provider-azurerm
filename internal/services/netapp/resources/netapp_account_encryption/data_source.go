// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package netapp_account_encryption

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-sdk/resource-manager/netapp/2026-05-01/netappaccounts"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	netappclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/netapp/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/netapp/models"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/netapp/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

func (r DataSource) ModelObject() any {
	return &models.NetAppAccountEncryptionDataSourceModel{}
}

func (r DataSource) ResourceType() string {
	return "azurerm_netapp_account_encryption"
}

func (r DataSource) Description() string {
	return "Use this data source to access information about an existing NetApp Account Encryption Resource."
}

func (r DataSource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return netappaccounts.ValidateNetAppAccountID
}

func (r DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"netapp_account_id": {
			Description:  "The ID of the NetApp Account where encryption will be set.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validate.ValidateNetAppAccountID,
		},
	}
}

func (r DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"user_assigned_identity_id": {
			Description: "The ID of the User Assigned Managed Identity.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"system_assigned_identity_principal_id": {
			Description: "The ID of the System Assigned Managed Identity.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"encryption_key": {
			Description: "The Key Vault encryption key.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"federated_client_id": {
			Description: "The Client ID of the multi-tenant Entra ID application used to access cross-tenant Key Vaults.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"cross_tenant_key_vault_resource_id": {
			Description: "The full resource ID of the cross-tenant Key Vault.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}

func (r DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := netappclient.From(metadata.Client).AccountClient

			var state models.NetAppAccountEncryptionDataSourceModel
			if err := metadata.Decode(&state); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			id, err := netappaccounts.ParseNetAppAccountID(state.NetAppAccountID)
			if err != nil {
				return err
			}

			resp, err := client.AccountsGet(ctx, pointer.From(id))
			if err != nil {
				if resp.HttpResponse.StatusCode == http.StatusNotFound {
					return fmt.Errorf("not found %s: %+v", id, err)
				}
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			model := resp.Model
			if model == nil {
				return fmt.Errorf("model is nil for %s", id)
			}

			if model.Properties == nil || model.Properties.Encryption == nil {
				return fmt.Errorf("encryption information does not exist for %s", id)
			}

			if model.Identity != nil {
				expanded, err := identity.FlattenLegacySystemAndUserAssignedMapToModel(model.Identity)
				if err != nil {
					return fmt.Errorf("flattening identity: %+v", err)
				}

				for _, identityInfo := range expanded {
					if identityInfo.Type == identity.TypeSystemAssigned {
						if identityInfo.PrincipalId != "" {
							state.SystemAssignedIdentityPrincipalID = identityInfo.PrincipalId
						}
					}

					if identityInfo.Type == identity.TypeUserAssigned {
						if len(identityInfo.IdentityIds) > 0 {
							state.UserAssignedIdentityID = identityInfo.IdentityIds[0]
						}
					}
				}
			}

			if model.Properties.Encryption != nil {
				encryptionKey, federatedClientID, err := flattenEncryption(model.Properties.Encryption)
				if err != nil {
					return fmt.Errorf("flattening encryption: %+v", err)
				}
				state.EncryptionKey = encryptionKey
				state.FederatedClientID = federatedClientID

				// Populate cross-tenant key vault resource ID only for cross-tenant scenarios (when federated_client_id is present)
				if federatedClientID != "" && model.Properties.Encryption.KeyVaultProperties != nil && model.Properties.Encryption.KeyVaultProperties.KeyVaultResourceId != nil {
					state.CrossTenantKeyVaultResourceID = pointer.From(model.Properties.Encryption.KeyVaultProperties.KeyVaultResourceId)
				}
			}

			metadata.SetID(id)

			return metadata.Encode(&state)
		},
	}
}
