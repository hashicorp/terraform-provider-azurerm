// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package disk_encryption_set

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	computeclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/compute/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/managedhsm/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Disk Encryption Set.",
		Read:        dataSourceDiskEncryptionSetRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the existing Disk Encryption Set.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"location": commonschema.LocationComputed(),

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"auto_key_rotation_enabled": {
					Description: "Whether the Azure Disk Encryption Set Key is automatically rotated to latest version.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"key_vault_key_url": {
					Description: "The URL for the Key Vault Key or Key Vault Secret that is currently being used by the service.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"identity": commonschema.SystemAssignedUserAssignedIdentityComputed(),

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceDiskEncryptionSetRead(d *pluginsdk.ResourceData, meta any) error {
	client := computeclient.From(meta).DiskEncryptionSetsClient
	env := account.From(meta).Environment
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := commonids.NewDiskEncryptionSetID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id)
	model := resp.Model
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("reading %s: %+v", id, err)
	}

	if model == nil {
		return fmt.Errorf("reading %s: `model` was nil", id)
	}

	d.SetId(id.ID())

	d.Set("name", id.DiskEncryptionSetName)
	d.Set("resource_group_name", id.ResourceGroupName)

	d.Set("location", location.NormalizeNilable(pointer.To(model.Location)))

	if props := model.Properties; props != nil {
		d.Set("auto_key_rotation_enabled", props.RotationToLatestKeyVersionEnabled)

		if props.ActiveKey != nil && props.ActiveKey.KeyURL != "" {
			keyVaultURI := props.ActiveKey.KeyURL
			isHSMURI, _, _, err := helpers.IsManagedHSMURI(env, keyVaultURI)
			if err != nil {
				return fmt.Errorf("parsing key vault URI: %+v", err)
			}
			if isHSMURI {
				d.Set("managed_hsm_key_id", keyVaultURI)
			} else {
				d.Set("key_vault_key_url", keyVaultURI)
			}
		}
	}

	flattenedIdentity, err := identity.FlattenSystemAndUserAssignedMap(model.Identity)
	if err != nil {
		return fmt.Errorf("flattening `identity`: %+v", err)
	}

	if err := d.Set("identity", flattenedIdentity); err != nil {
		return fmt.Errorf("setting `identity`: %+v", err)
	}

	return tags.FlattenAndSet(d, model.Tags)
}
