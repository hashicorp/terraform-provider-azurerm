// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_management_policy

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	storageclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Storage Management Policy.",
		Read:        dataSourceStorageManagementPolicyRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"storage_account_id": {
					Description: "The ID of the Storage Account to retrieve the management policy for.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},
				"rule": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},
							"enabled": {
								Type:     pluginsdk.TypeBool,
								Computed: true,
							},
							"filters": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"prefix_match": {
											Description: "An array of strings for prefixes to be matched.",
											Type:        pluginsdk.TypeSet,
											Computed:    true,
											Set:         pluginsdk.HashString,
											Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
										},
										"blob_types": {
											Description: "An array of predefined values.",
											Type:        pluginsdk.TypeSet,
											Computed:    true,
											Set:         pluginsdk.HashString,
											Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
										},

										"match_blob_index_tag": {
											Description: "The block defines the blob index tag based filtering for blob objects.",
											Type:        pluginsdk.TypeList,
											Computed:    true,
											Elem: &pluginsdk.Resource{
												Schema: map[string]*pluginsdk.Schema{
													"name": {
														Description: "The filter tag name used for tag based filtering for blob objects.",
														Type:        pluginsdk.TypeString,
														Computed:    true,
													},

													"operation": {
														Description: "The comparison operator which is used for object comparison and filtering.",
														Type:        pluginsdk.TypeString,
														Computed:    true,
													},

													"value": {
														Description: "The filter tag value used for tag based filtering for blob objects.",
														Type:        pluginsdk.TypeString,
														Computed:    true,
													},
												},
											},
										},
									},
								},
							},
							"actions": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"base_blob": {
											Type:     pluginsdk.TypeList,
											Computed: true,
											Elem: &pluginsdk.Resource{
												Schema: map[string]*pluginsdk.Schema{
													"tier_to_cool_after_days_since_modification_greater_than": {
														Description: "The age in days after last modification to tier blobs to cool storage. Supports blob currently at Hot tier.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
													"tier_to_cool_after_days_since_last_access_time_greater_than": {
														Description: "The age in days after last access time to tier blobs to cool storage. Supports blob currently at Hot tier.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
													"auto_tier_to_hot_from_cool_enabled": {
														Description: "Whether a blob tier is automatically changed from cool back to hot if it is accessed again after being changed to cool.",
														Type:        pluginsdk.TypeBool,
														Computed:    true,
													},
													"tier_to_cool_after_days_since_creation_greater_than": {
														Description: "Optional The age in days after creation to cool storage. Supports blob currently at Hot tier.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
													"tier_to_archive_after_days_since_modification_greater_than": {
														Description: "The age in days after last modification to tier blobs to archive storage.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
													"tier_to_archive_after_days_since_last_access_time_greater_than": {
														Description: "The age in days after last access time to tier blobs to archive storage.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
													"tier_to_archive_after_days_since_last_tier_change_greater_than": {
														Description: "The age in days after last tier change to the blobs to skip to be archived.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
													"tier_to_archive_after_days_since_creation_greater_than": {
														Description: "The age in days after creation to archive storage.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
													"tier_to_cold_after_days_since_modification_greater_than": {
														Description: "The age in days after last modification to tier blobs to cold storage. Supports blob currently at Hot tier.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
													"tier_to_cold_after_days_since_last_access_time_greater_than": {
														Description: "The age in days after last access time to tier blobs to cold storage. Supports blob currently at Hot tier.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
													"tier_to_cold_after_days_since_creation_greater_than": {
														Description: "Optional The age in days after creation to cold storage. Supports blob currently at Hot tier.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
													"delete_after_days_since_modification_greater_than": {
														Description: "The age in days after last modification to delete the blob.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
													"delete_after_days_since_last_access_time_greater_than": {
														Description: "The age in days after last access time to delete the blob.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
													"delete_after_days_since_creation_greater_than": {
														Description: "The age in days after creation to delete the blob.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
												},
											},
										},
										"snapshot": {
											Type:     pluginsdk.TypeList,
											Computed: true,
											Elem: &pluginsdk.Resource{
												Schema: map[string]*pluginsdk.Schema{
													"change_tier_to_archive_after_days_since_creation": {
														Description: "The age in days after creation to tier blob snapshot to archive storage.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
													"tier_to_archive_after_days_since_last_tier_change_greater_than": {
														Description: "The age in days after last tier change to the blobs to skip to be archived.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
													"change_tier_to_cool_after_days_since_creation": {
														Description: "The age in days after creation to tier blob snapshot to cool storage.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
													"tier_to_cold_after_days_since_creation_greater_than": {
														Description: "Optional The age in days after creation to cold storage. Supports blob currently at Hot tier.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
													"delete_after_days_since_creation_greater_than": {
														Description: "The age in days after creation to delete the blob snapshot.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
												},
											},
										},
										"version": {
											Type:     pluginsdk.TypeList,
											Computed: true,
											Elem: &pluginsdk.Resource{
												Schema: map[string]*pluginsdk.Schema{
													"change_tier_to_archive_after_days_since_creation": {
														Description: "The age in days after creation to tier blob version to archive storage.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
													"tier_to_archive_after_days_since_last_tier_change_greater_than": {
														Description: "The age in days after last tier change to the blobs to skip to be archived.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
													"change_tier_to_cool_after_days_since_creation": {
														Description: "The age in days after creation to tier blob version to cool storage.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
													"tier_to_cold_after_days_since_creation_greater_than": {
														Description: "Optional The age in days after creation to cold storage. Supports blob currently at Hot tier.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
													"delete_after_days_since_creation": {
														Description: "The age in days after creation to delete the blob version.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			}
		}),
	}
}

func dataSourceStorageManagementPolicyRead(d *pluginsdk.ResourceData, meta any) error {
	client := storageclient.From(meta).ResourceManager.ManagementPolicies
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	storageAccountId, err := commonids.ParseStorageAccountID(d.Get("storage_account_id").(string))
	if err != nil {
		return err
	}

	id := parse.NewStorageAccountManagementPolicyID(storageAccountId.SubscriptionId, storageAccountId.ResourceGroupName, storageAccountId.StorageAccountName, "default")
	resp, err := client.Get(ctx, *storageAccountId)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	if model := resp.Model; model != nil {
		if props := model.Properties; props != nil {
			if err := d.Set("rule", flattenStorageManagementPolicyRules(props.Policy.Rules)); err != nil {
				return fmt.Errorf("flattening `rule`: %+v", err)
			}
		}
	}

	return nil
}
