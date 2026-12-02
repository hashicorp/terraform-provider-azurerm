// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package storage_account_local_user

import (
	"context"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	computevalidate "github.com/hashicorp/terraform-provider-azurerm/internal/services/compute/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/suppress"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name which should be used for this Storage Account Local User.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.LocalUserName,
		},
		"storage_account_id": {
			Description:  "The ID of the Storage Account that this Storage Account Local User resides in.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: commonids.ValidateStorageAccountID,
		},
		"ssh_key_enabled": {
			Description:  "Whether SSH Key Authentication is enabled.",
			Type:         pluginsdk.TypeBool,
			Optional:     true,
			Default:      false,
			AtLeastOneOf: []string{"ssh_key_enabled", "ssh_password_enabled"},
		},
		"ssh_password_enabled": {
			Description:  "Whether SSH Password Authentication is enabled.",
			Type:         pluginsdk.TypeBool,
			Optional:     true,
			Default:      false,
			AtLeastOneOf: []string{"ssh_key_enabled", "ssh_password_enabled"},
		},
		"home_directory": {
			Description: "The home directory of the Storage Account Local User.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
		},
		"ssh_authorized_key": {
			Type:         pluginsdk.TypeList,
			Optional:     true,
			RequiredWith: []string{"ssh_key_enabled"},
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"key": {
						Description:      "The public key value of this SSH authorized key.",
						Type:             pluginsdk.TypeString,
						Required:         true,
						ValidateFunc:     computevalidate.SSHKey,
						DiffSuppressFunc: suppress.SSHKey,
					},
					"description": {
						Description: "The description of this SSH authorized key.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},
				},
			},
		},
		"permission_scope": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"permissions": {
						Type:     pluginsdk.TypeList,
						Required: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"read": {
									Description: "Whether the Local User has the read permission for this scope.",
									Type:        pluginsdk.TypeBool,
									Optional:    true,
									Default:     false,
								},

								"write": {
									Description: "Whether the Local User has the write permission for this scope.",
									Type:        pluginsdk.TypeBool,
									Optional:    true,
									Default:     false,
								},

								"delete": {
									Description: "Whether the Local User has the delete permission for this scope.",
									Type:        pluginsdk.TypeBool,
									Optional:    true,
									Default:     false,
								},

								"list": {
									Description: "Whether the Local User has the list permission for this scope.",
									Type:        pluginsdk.TypeBool,
									Optional:    true,
									Default:     false,
								},

								"create": {
									Description: "Whether the Local User has the create permission for this scope.",
									Type:        pluginsdk.TypeBool,
									Optional:    true,
									Default:     false,
								},
							},
						},
					},
					"service": {
						Description: "The storage service used by this Storage Account Local User.",
						Type:        pluginsdk.TypeString,
						Required:    true,
						ValidateFunc: validation.StringInSlice(
							// Replace the string literal with enum once https://github.com/Azure/azure-rest-api-specs/pull/21845 is merged
							[]string{"blob", "file"},
							false,
						),
					},
					"resource_name": {
						Description:  "The container name (when `service` is set to `blob`) or the file share name (when `service` is set to `file`), used by the Storage Account Local User.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
				},
			},
		},
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"sid": {
			Description: "The unique Security Identifier of this Storage Account Local User.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
			Sensitive:   true,
		},
		"password": {
			Description: "The value of the password, which is only available when `ssh_password_enabled` is set to `true`.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
			Sensitive:   true,
		},
	}
}

func (r Resource) CustomizeDiff() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			diff := metadata.ResourceDiff
			if diff.HasChange("ssh_password_enabled") {
				if err := diff.SetNewComputed("password"); err != nil {
					return err
				}
			}
			return nil
		},
		Timeout: 5 * time.Minute,
	}
}
