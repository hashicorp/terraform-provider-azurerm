// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package key_vault_managed_hardware_security_module_key

import (
	"context"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/keyvault/2026-02-01/managedhsms"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	managedhsmclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/managedhsm/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/managedhsm/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tags"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type KeyVaultMHSMKeyDataSourceModel struct {
	ManagedHSMID   string         `tfschema:"managed_hsm_id"`
	Name           string         `tfschema:"name"`
	KeyType        string         `tfschema:"key_type"`
	KeyOpts        []string       `tfschema:"key_opts"`
	KeySize        int64          `tfschema:"key_size"`
	Curve          string         `tfschema:"curve"`
	NotBeforeDate  string         `tfschema:"not_before_date"`
	ExpirationDate string         `tfschema:"expiration_date"`
	Tags           map[string]any `tfschema:"tags"`
	VersionedId    string         `tfschema:"versioned_id"`
	Version        string         `tfschema:"version"`
}

type DataSource struct{}

// Arguments implements sdk.DataSource.
func (k DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name of the Managed Hardware Security Module Key.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
		},
		"managed_hsm_id": {
			Description:  "The ID of the Managed Hardware Security Module instance where the Key resides, available on the `azurerm_key_vault_managed_hardware_security_module_key` Data Source / Resource.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: managedhsms.ValidateManagedHSMID,
		},
	}
}

// Attributes implements sdk.DataSource.
func (k DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"key_type": {
			Description: "The Key Type of this Managed Hardware Security Module Key.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"key_size": {
			Description: "The Size of this Managed Hardware Security Module Key.",
			Type:        pluginsdk.TypeInt,
			Computed:    true,
		},

		"curve": {
			Description: "The EC Curve name of this Managed Hardware Security Module Key.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"version": {
			Description: "The current version of the Managed Hardware Security Module Key.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"key_opts": {
			Description: "A list of JSON web key operations assigned to this Managed Hardware Security Module Key.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"not_before_date": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"expiration_date": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"versioned_id": {
			Description: "The versioned ID of the Managed Hardware Security Module Key.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"tags": commonschema.TagsDataSource(),
	}
}

func (k DataSource) ModelObject() any {
	return &KeyVaultMHSMKeyDataSourceModel{}
}

func (k DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: time.Minute * 5,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := managedhsmclient.From(metadata.Client).DataPlaneRoleDefinitionsClient
			domainSuffix, ok := account.From(metadata.Client).Environment.ManagedHSM.DomainSuffix()
			if !ok {
				return fmt.Errorf("could not determine Managed HSM domain suffix for environment %q", account.From(metadata.Client).Environment.Name)
			}

			var config KeyVaultMHSMKeyDataSourceModel
			if err := metadata.Decode(&config); err != nil {
				return err
			}

			managedHsmId, err := managedhsms.ParseManagedHSMID(config.ManagedHSMID)
			if err != nil {
				return err
			}
			id := parse.NewManagedHSMDataPlaneVersionlessKeyID(managedHsmId.ManagedHSMName, *domainSuffix, config.Name)

			resp, err := client.GetKey(ctx, id.BaseUri(), id.KeyName, "")
			if err != nil {
				if response.WasNotFound(resp.Response.Response) {
					return fmt.Errorf("key %q not found", config.Name)
				}
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			if key := resp.Key; key != nil {
				config.Name = id.KeyName
				config.ManagedHSMID = managedHsmId.ID()
				config.KeyType = string(key.Kty)
				config.KeyOpts = flattenKeyVaultKeyOptions(key.KeyOps)
				config.Curve = string(key.Crv)
				config.Tags = tags.Flatten(resp.Tags)

				versionedID, err := parse.ManagedHSMDataPlaneVersionedKeyID(*key.Kid, domainSuffix)
				if err != nil {
					return fmt.Errorf("parsing versioned ID: %+v", err)
				}
				config.VersionedId = versionedID.ID()
				config.Version = versionedID.KeyVersion

				if key.N != nil {
					nBytes, err := base64.RawURLEncoding.DecodeString(*key.N)
					if err != nil {
						return fmt.Errorf("could not decode N: %+v", err)
					}
					config.KeySize = int64(len(nBytes) * 8)
				}

				if attributes := resp.Attributes; attributes != nil {
					if v := attributes.NotBefore; v != nil {
						config.NotBeforeDate = time.Time(*v).Format(time.RFC3339)
					}

					if v := attributes.Expires; v != nil {
						config.ExpirationDate = time.Time(*v).Format(time.RFC3339)
					}
				}
			}

			metadata.SetID(id)
			return metadata.Encode(&config)
		},
	}
}

func (k DataSource) ResourceType() string {
	return "azurerm_key_vault_managed_hardware_security_module_key"
}

func (k DataSource) Description() string {
	return "Use this data source to access information about an existing Managed Hardware Security Module Key."
}

var _ sdk.DataSource = DataSource{}
