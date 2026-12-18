// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package key_vault_secret

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/keyvault"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/data-plane/keyvault/7-4/secrets"
	keyvaultclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/keyvault/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/keyvault/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Key Vault Secret.",
		Read:        dataSourceKeyVaultSecretRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			// TODO: Change this back to 5min, once https://github.com/hashicorp/terraform-provider-azurerm/issues/11059 is addressed.
			Read: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Key Vault Secret.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: keyvault.ValidateNestedItemName,
				},

				"key_vault_id": commonschema.ResourceIDReferenceRequired(&commonids.KeyVaultId{}, "Key Vault"),

				"value": {
					Description: "The value of the Key Vault Secret.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"content_type": {
					Description: "The content type for the Key Vault Secret.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"not_before_date": {
					Description: "The earliest date at which the Key Vault Secret can be used.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"expiration_date": {
					Description: "The date and time at which the Key Vault Secret expires and is no longer valid.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"version": {
					Description: "The version of the Key Vault Secret.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
				},

				"versionless_id": {
					Description: "The Versionless ID of the Key Vault Secret. This can be used to always get latest secret value, and enable fetching automatically rotating secrets.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"resource_id": {
					Description: "The (Versioned) ID for this Key Vault Secret. This property points to a specific version of a Key Vault Secret, as such using this won't auto-rotate values if used in other Azure Services.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"resource_versionless_id": {
					Description: "The Versionless ID of the Key Vault Secret. This property allows other Azure Services (that support it) to auto-rotate their value when the Key Vault Secret is updated.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceKeyVaultSecretRead(d *pluginsdk.ResourceData, meta any) error {
	keyVaultsClient := keyvaultclient.From(meta)
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	name := d.Get("name").(string)
	version := d.Get("version").(string)
	keyVaultId, err := commonids.ParseKeyVaultID(d.Get("key_vault_id").(string))
	if err != nil {
		return err
	}

	keyVaultBaseUri, err := keyVaultsClient.BaseUriForKeyVault(ctx, *keyVaultId)
	if err != nil {
		return fmt.Errorf("looking up Secret %q vault url from id %q: %+v", name, *keyVaultId, err)
	}

	client := keyvaultclient.From(meta).DataPlaneKeyVaultClient.Secrets.Clone(*keyVaultBaseUri)
	secretVersionId := secrets.NewSecretversionID(*keyVaultBaseUri, name, version)

	resp, err := client.GetSecret(ctx, secretVersionId)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("KeyVault Secret %q (KeyVault URI %q) does not exist", name, *keyVaultBaseUri)
		}
		return fmt.Errorf("making Read request on Azure KeyVault Secret %s: %+v", name, err)
	}

	if resp.Model == nil || resp.Model.Id == nil {
		return fmt.Errorf("retrieving secret `%s`: unable to determine secret ID", name)
	}

	// the version may have changed, so parse the updated id
	secretId, err := keyvault.ParseNestedItemID(pointer.From(resp.Model.Id), keyvault.VersionTypeVersioned, keyvault.NestedItemTypeSecret)
	if err != nil {
		return err
	}

	d.SetId(secretId.ID())

	d.Set("name", secretId.Name)
	d.Set("key_vault_id", keyVaultId.ID())
	d.Set("value", resp.Model.Value)
	d.Set("version", secretId.Version)
	d.Set("content_type", resp.Model.ContentType)
	if attributes := resp.Model.Attributes; attributes != nil {
		notBeforeDate := ""
		if v := attributes.Nbf; v != nil {
			notBeforeDate = time.Unix(*v, 0).UTC().Format(time.RFC3339)
		}
		d.Set("not_before_date", notBeforeDate)

		expirationDate := ""
		if v := attributes.Exp; v != nil {
			expirationDate = time.Unix(*v, 0).UTC().Format(time.RFC3339)
		}
		d.Set("expiration_date", expirationDate)
	}
	d.Set("versionless_id", secretId.VersionlessID())

	d.Set("resource_id", parse.NewSecretID(keyVaultId.SubscriptionId, keyVaultId.ResourceGroupName, keyVaultId.VaultName, secretId.Name, secretId.Version).ID())
	d.Set("resource_versionless_id", parse.NewSecretVersionlessID(keyVaultId.SubscriptionId, keyVaultId.ResourceGroupName, keyVaultId.VaultName, secretId.Name).ID())

	return tags.FlattenAndSet(d, resp.Model.Tags)
}
