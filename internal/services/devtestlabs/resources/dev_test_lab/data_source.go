// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package dev_test_lab

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/devtestlab/2018-09-15/labs"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	devtestlabsclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/devtestlabs/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/devtestlabs/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/devtestlabs/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tags"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Dev Test Lab.",
		Read:        dataSourceDevTestLabRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Dev Test Lab.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.DevTestLabName(),
				},

				"location": commonschema.LocationComputed(),

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"storage_type": {
					Description: "The type of storage used by the Dev Test Lab.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"tags": commonschema.TagsDataSource(),

				"artifacts_storage_account_id": {
					Description: "The ID of the Storage Account used for Artifact Storage.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"default_storage_account_id": {
					Description: "The ID of the Default Storage Account for this Dev Test Lab.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"default_premium_storage_account_id": {
					Description: "The ID of the Default Premium Storage Account for this Dev Test Lab.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"key_vault_id": {
					Description: "The ID of the Key used for this Dev Test Lab.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"premium_data_disk_storage_account_id": {
					Description: "The ID of the Storage Account used for Storage of Premium Data Disk.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"unique_identifier": {
					Description: "The unique immutable identifier of the Dev Test Lab.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
			}
		}),
	}
}

func dataSourceDevTestLabRead(d *pluginsdk.ResourceData, meta any) error {
	client := devtestlabsclient.From(meta).LabsClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := labs.NewLabID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id, labs.GetOperationOptions{})
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("making Read request on %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.LabName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.NormalizeNilable(model.Location))

		props := model.Properties
		d.Set("storage_type", pointer.FromEnum(props.LabStorageType))

		// Computed fields
		d.Set("artifacts_storage_account_id", props.ArtifactsStorageAccount)
		d.Set("default_storage_account_id", props.DefaultStorageAccount)
		d.Set("default_premium_storage_account_id", props.DefaultPremiumStorageAccount)
		d.Set("key_vault_id", props.VaultName)
		d.Set("premium_data_disk_storage_account_id", props.PremiumDataDiskStorageAccount)
		d.Set("unique_identifier", props.UniqueIdentifier)

		if err = tags.FlattenAndSet(d, helpers.FlattenTags(model.Tags)); err != nil {
			return err
		}
	}
	return nil
}
