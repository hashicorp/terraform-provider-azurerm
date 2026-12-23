// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_management_policy

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func storageManagementPolicySchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"storage_account_id": {
			Description:  "The ID of the Storage Account to apply the management policy to.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: commonids.ValidateStorageAccountID,
		},
		"rule": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MinItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description:  "The name of the rule. Rule name is case-sensitive.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"enabled": {
						Description: "Boolean to specify whether the rule is enabled.",
						Type:        pluginsdk.TypeBool,
						Required:    true,
					},
					"filters": {
						Type:     pluginsdk.TypeList,
						Required: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"blob_types": {
									Description: "An array of predefined values.",
									Type:        pluginsdk.TypeSet,
									Required:    true,
									Set:         pluginsdk.HashString,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
										ValidateFunc: validation.StringInSlice([]string{
											"blockBlob",
											"appendBlob",
										}, false),
									},
								},
								"prefix_match": {
									Description: "An array of strings for prefixes to be matched.",
									Type:        pluginsdk.TypeSet,
									Optional:    true,
									Set:         pluginsdk.HashString,
									Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
								},
								"match_blob_index_tag": {
									Description: "The block defines the blob index tag based filtering for blob objects.",
									Type:        pluginsdk.TypeSet,
									Optional:    true,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"name": {
												Description:  "The filter tag name used for tag based filtering for blob objects.",
												Type:         pluginsdk.TypeString,
												Required:     true,
												ValidateFunc: validation.StringLenBetween(1, 128),
											},

											"operation": {
												Description: "The comparison operator which is used for object comparison and filtering.",
												Type:        pluginsdk.TypeString,
												Optional:    true,
												Default:     "==",
												ValidateFunc: validation.StringInSlice([]string{
													"==",
												}, false),
											},

											"value": {
												Description:  "The filter tag value used for tag based filtering for blob objects.",
												Type:         pluginsdk.TypeString,
												Required:     true,
												ValidateFunc: validation.StringLenBetween(0, 256),
											},
										},
									},
								},
							},
						},
					},
					// lintignore:XS003
					"actions": {
						Type:     pluginsdk.TypeList,
						Required: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								// lintignore:XS003
								"base_blob": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									MaxItems: 1,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"tier_to_cool_after_days_since_modification_greater_than": {
												Description:  "The age in days after last modification to tier blobs to cool storage. Supports blob currently at Hot tier.",
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												Default:      -1,
												ValidateFunc: validation.IntBetween(0, 99999),
											},
											"tier_to_cool_after_days_since_last_access_time_greater_than": {
												Description:  "The age in days after last access time to tier blobs to cool storage. Supports blob currently at Hot tier.",
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												Default:      -1,
												ValidateFunc: validation.IntBetween(0, 99999),
											},
											"auto_tier_to_hot_from_cool_enabled": {
												Description: "Whether a blob should automatically be tiered from cool back to hot if it's accessed again after being tiered to cool.",
												Type:        pluginsdk.TypeBool,
												Optional:    true,
											},
											"tier_to_cool_after_days_since_creation_greater_than": {
												Description:  "The age in days after creation to cool storage. Supports blob currently at Hot tier.",
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												Default:      -1,
												ValidateFunc: validation.IntBetween(0, 99999),
											},
											"tier_to_archive_after_days_since_modification_greater_than": {
												Description:  "The age in days after last modification to tier blobs to archive storage. Supports blob currently at Hot or Cool tier.",
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												Default:      -1,
												ValidateFunc: validation.IntBetween(0, 99999),
											},
											"tier_to_archive_after_days_since_last_access_time_greater_than": {
												Description:  "The age in days after last access time to tier blobs to archive storage. Supports blob currently at Hot or Cool tier.",
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												Default:      -1,
												ValidateFunc: validation.IntBetween(0, 99999),
											},
											"tier_to_archive_after_days_since_last_tier_change_greater_than": {
												Description:  "The age in days after last tier change to the blobs to skip to be archived.",
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												Default:      -1,
												ValidateFunc: validation.IntBetween(0, 99999),
											},
											"tier_to_archive_after_days_since_creation_greater_than": {
												Description:  "The age in days after creation to archive storage. Supports blob currently at Hot or Cool tier.",
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												Default:      -1,
												ValidateFunc: validation.IntBetween(0, 99999),
											},
											"tier_to_cold_after_days_since_modification_greater_than": {
												Description:  "The age in days after last modification to tier blobs to cold storage. Supports blob currently at Hot tier.",
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												Default:      -1,
												ValidateFunc: validation.IntBetween(0, 99999),
											},
											"tier_to_cold_after_days_since_last_access_time_greater_than": {
												Description:  "The age in days after last access time to tier blobs to cold storage. Supports blob currently at Hot tier.",
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												Default:      -1,
												ValidateFunc: validation.IntBetween(0, 99999),
											},
											"tier_to_cold_after_days_since_creation_greater_than": {
												Description:  "The age in days after creation to cold storage. Supports blob currently at Hot tier.",
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												Default:      -1,
												ValidateFunc: validation.IntBetween(0, 99999),
											},
											"delete_after_days_since_modification_greater_than": {
												Description:  "The age in days after last modification to delete the blob.",
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												Default:      -1,
												ValidateFunc: validation.IntBetween(0, 99999),
											},
											"delete_after_days_since_last_access_time_greater_than": {
												Description:  "The age in days after last access time to delete the blob.",
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												Default:      -1,
												ValidateFunc: validation.IntBetween(0, 99999),
											},
											"delete_after_days_since_creation_greater_than": {
												Description:  "The age in days after creation to delete the blob.",
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												Default:      -1,
												ValidateFunc: validation.IntBetween(0, 99999),
											},
										},
									},
								},
								// lintignore:XS003
								"snapshot": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									MaxItems: 1,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"change_tier_to_archive_after_days_since_creation": {
												Description:  "The age in days after creation to tier blob snapshot to archive storage.",
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												Default:      -1,
												ValidateFunc: validation.IntBetween(0, 99999),
											},
											"tier_to_archive_after_days_since_last_tier_change_greater_than": {
												Description:  "The age in days after last tier change to the blobs to skip to be archived.",
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												Default:      -1,
												ValidateFunc: validation.IntBetween(0, 99999),
											},
											"change_tier_to_cool_after_days_since_creation": {
												Description:  "The age in days after creation to tier blob snapshot to cool storage.",
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												Default:      -1,
												ValidateFunc: validation.IntBetween(0, 99999),
											},
											"tier_to_cold_after_days_since_creation_greater_than": {
												Description:  "The age in days after creation to cold storage. Supports blob currently at Hot tier.",
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												Default:      -1,
												ValidateFunc: validation.IntBetween(0, 99999),
											},
											"delete_after_days_since_creation_greater_than": {
												Description:  "The age in days after creation to delete the blob snapshot.",
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												Default:      -1,
												ValidateFunc: validation.IntBetween(0, 99999),
											},
										},
									},
								},
								"version": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									MaxItems: 1,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"change_tier_to_archive_after_days_since_creation": {
												Description:  "The age in days after creation to tier blob version to archive storage.",
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												Default:      -1,
												ValidateFunc: validation.IntBetween(0, 99999),
											},
											"tier_to_archive_after_days_since_last_tier_change_greater_than": {
												Description:  "The age in days after last tier change to the blobs to skip to be archived.",
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												Default:      -1,
												ValidateFunc: validation.IntBetween(0, 99999),
											},
											"change_tier_to_cool_after_days_since_creation": {
												Description:  "The age in days creation create to tier blob version to cool storage.",
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												Default:      -1,
												ValidateFunc: validation.IntBetween(0, 99999),
											},
											"tier_to_cold_after_days_since_creation_greater_than": {
												Description:  "The age in days after creation to cold storage. Supports blob currently at Hot tier.",
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												Default:      -1,
												ValidateFunc: validation.IntBetween(0, 99999),
											},
											"delete_after_days_since_creation": {
												Description:  "The age in days after creation to delete the blob version.",
												Type:         pluginsdk.TypeInt,
												Optional:     true,
												Default:      -1,
												ValidateFunc: validation.IntBetween(0, 99999),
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
}
