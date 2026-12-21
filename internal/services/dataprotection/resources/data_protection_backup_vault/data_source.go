// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_protection_backup_vault

import (
	"fmt"
	"regexp"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/dataprotection/2025-07-01/backupvaultresources"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	dataprotectionclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/dataprotection/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tags"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	resource := &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Backup Vault.",
		Read:        dataSourceDataProtectionBackupVaultRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		Schema: map[string]*pluginsdk.Schema{
			"name": {
				Description: "The name of the Backup Vault.",
				Type:        pluginsdk.TypeString,
				Required:    true,
				ValidateFunc: validation.StringMatch(
					regexp.MustCompile("^[-a-zA-Z0-9]{2,50}$"),
					"DataProtection BackupVault name must be 2 - 50 characters long, contain only letters, numbers and hyphens.).",
				),
			},

			"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

			"location": commonschema.LocationComputed(),

			"storage_settings": {
				Description: "The storage settings for this Backup Vault.",
				Type:        pluginsdk.TypeList,
				Computed:    true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"datastore_type": {
							Description: "The type of the data store.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
						"redundancy": {
							Description: "The backup storage redundancy.",
							Type:        pluginsdk.TypeString,
							Computed:    true,
						},
					},
				},
			},

			"identity": commonschema.SystemAssignedUserAssignedIdentityComputed(),

			"tags": commonschema.TagsDataSource(),
		},
	}

	if !features.SixPointOh() {
		delete(resource.Schema, "storage_settings")
		resource.Schema["datastore_type"] = &pluginsdk.Schema{
			Description: "The type of the data store.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		}
		resource.Schema["redundancy"] = &pluginsdk.Schema{
			Description: "The backup storage redundancy.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		}
	}

	return resource
}

func dataSourceDataProtectionBackupVaultRead(d *pluginsdk.ResourceData, meta any) error {
	client := dataprotectionclient.From(meta).BackupVaultClient
	ctx, cancel := timeouts.ForRead(meta, d)
	subscriptionId := account.From(meta).SubscriptionId
	defer cancel()

	name := d.Get("name").(string)
	resourceGroup := d.Get("resource_group_name").(string)

	id := backupvaultresources.NewBackupVaultID(subscriptionId, resourceGroup, name)

	resp, err := client.BackupVaultsGet(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving DataProtection BackupVault (%q): %+v", id, err)
	}

	d.SetId(id.ID())
	d.Set("name", id.BackupVaultName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.NormalizeNilable(pointer.To(model.Location)))

		identity, err := dataSourceFlattenBackupVaultDppIdentityDetails(model.Identity)
		if err != nil {
			return err
		}
		d.Set("identity", identity)

		if err = tags.FlattenAndSet(d, flattenTags(model.Tags)); err != nil {
			return err
		}

		if !features.SixPointOh() {
			datastoreType, redundancy := flattenBackupVaultStorageSettingsLegacy(model.Properties.StorageSettings, "")
			d.Set("datastore_type", datastoreType)
			d.Set("redundancy", redundancy)
			return nil
		}

		if err := d.Set("storage_settings", flattenBackupVaultStorageSettings(model.Properties.StorageSettings)); err != nil {
			return fmt.Errorf("setting `storage_settings`: %+v", err)
		}
	}
	return nil
}

func dataSourceFlattenBackupVaultDppIdentityDetails(input *backupvaultresources.DppIdentityDetails) (*[]any, error) {
	var config *identity.SystemAndUserAssignedMap
	if input != nil {
		config = &identity.SystemAndUserAssignedMap{
			Type: identity.Type(*input.Type),
		}

		config.PrincipalId = pointer.From(input.PrincipalId)
		config.TenantId = pointer.From(input.TenantId)

		if len(pointer.From(input.UserAssignedIdentities)) > 0 {
			config.IdentityIds = make(map[string]identity.UserAssignedIdentityDetails)
			for k, v := range *input.UserAssignedIdentities {
				config.IdentityIds[k] = identity.UserAssignedIdentityDetails{
					ClientId:    v.ClientId,
					PrincipalId: v.PrincipalId,
				}
			}
		}
	}

	return identity.FlattenSystemAndUserAssignedMap(config)
}
