// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package key_vault_managed_hardware_security_module

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/keyvault/2026-02-01/managedhsms"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	managedhsmclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/managedhsm/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/managedhsm/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Key Vault Managed Hardware Security Module.",
		Read:        dataSourceKeyVaultManagedHardwareSecurityModuleRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Key Vault Managed Hardware Security Module.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.ManagedHardwareSecurityModuleName,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"sku_name": {
					Description: "The name of the SKU used for this Key Vault Managed Hardware Security Module.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"admin_object_ids": {
					Description: "A list of administrators object IDs for the Key Vault Managed Hardware Security Module.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"tenant_id": {
					Description: "The Azure Active Directory Tenant ID used for authenticating requests to the Key Vault Managed Hardware Security Module.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"purge_protection_enabled": {
					Description: "Whether purge protection is enabled on this Key Vault Managed Hardware Security Module.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"soft_delete_retention_days": {
					Description: "The number of days that items should be retained for soft-deleted.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"hsm_uri": {
					Description: "The URI of the Hardware Security Module for performing operations on keys and secrets.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceKeyVaultManagedHardwareSecurityModuleRead(d *pluginsdk.ResourceData, meta any) error {
	client := managedhsmclient.From(meta).ManagedHsmClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := managedhsms.NewManagedHSMID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))
	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s does not exist", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.ManagedHSMName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.NormalizeNilable(model.Location))

		skuName := ""
		if sku := model.Sku; sku != nil {
			skuName = string(sku.Name)
		}
		d.Set("sku_name", skuName)

		if props := model.Properties; props != nil {
			d.Set("tenant_id", pointer.From(props.TenantId))
			d.Set("admin_object_ids", pluginsdk.FlattenSlice(props.InitialAdminObjectIds))
			d.Set("hsm_uri", props.HsmUri)
			d.Set("purge_protection_enabled", props.EnablePurgeProtection)
			d.Set("soft_delete_retention_days", props.SoftDeleteRetentionInDays)
		}

		if err := tags.FlattenAndSet(d, model.Tags); err != nil {
			return fmt.Errorf("setting `tags`: %+v", err)
		}
	}

	return nil
}
