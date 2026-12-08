// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_node_pool

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/hcpopenshiftclusters"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/nodepools"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (r Resource) CustomizeDiff() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			diff := metadata.ResourceDiff
			minPath, maxPath := "auto_scaling.0.min", "auto_scaling.0.max"
			if diff.NewValueKnown(minPath) && diff.NewValueKnown(maxPath) && diff.Get(minPath).(int) > diff.Get(maxPath).(int) {
				return errors.New("`auto_scaling.min` must not exceed `auto_scaling.max`")
			}
			zonePath := "platform.0.availability_zone"
			if diff.NewValueKnown(zonePath) && diff.Get(zonePath).(string) == "" {
				for _, path := range []string{minPath, maxPath} {
					if diff.NewValueKnown(path) && diff.Get(path).(int) > 200 {
						return fmt.Errorf("`%s` must not exceed 200 when `platform.availability_zone` is not specified", path)
					}
				}
			}
			return nil
		},
	}
}

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Type:     pluginsdk.TypeString,
			Required: true,
			ForceNew: true,
			ValidateFunc: validation.StringMatch(
				regexp.MustCompile(`^[a-zA-Z]([-a-zA-Z0-9]{0,13}[a-zA-Z0-9])?$`),
				"must begin with a letter, end with a letter or number, contain only letters, numbers and hyphens, and be between 1 and 15 characters in length",
			),
		},

		"hcp_openshift_cluster_id": {
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: hcpopenshiftclusters.ValidateHcpOpenShiftClusterID,
		},

		"platform": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"vm_size": {
						Type:         pluginsdk.TypeString,
						Required:     true,
						ForceNew:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"availability_zone": {
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ForceNew:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"enable_encryption_at_host": {
						Type:     pluginsdk.TypeBool,
						Optional: true,
						ForceNew: true,
						Default:  false,
					},
					"os_disk": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						// NOTE: O+C - If this block is omitted, Azure still returns the default values for the fields that have them.
						Computed: true,
						ForceNew: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"disk_storage_account_type": {
									Type:         pluginsdk.TypeString,
									Optional:     true,
									Default:      nodepools.DiskStorageAccountTypePremiumLRS,
									ValidateFunc: validation.StringInSlice(nodepools.PossibleValuesForDiskStorageAccountType(), false),
								},
								"disk_type": {
									Type:         pluginsdk.TypeString,
									Optional:     true,
									Default:      nodepools.OsDiskTypeManaged,
									ValidateFunc: validation.StringInSlice(nodepools.PossibleValuesForOsDiskType(), false),
								},
								"encryption_set_id": {
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ValidateFunc: commonids.ValidateDiskEncryptionSetID,
								},
								"size_gb": {
									Type:         pluginsdk.TypeInt,
									Optional:     true,
									Default:      64,
									ValidateFunc: validation.IntAtLeast(1),
								},
							},
						},
					},
					"subnet_id": {
						Type:     pluginsdk.TypeString,
						Optional: true,
						// NOTE: O+C - If this field is omitted, Azure populates it with the parent HCP cluster's worker subnet ID and returns that.
						Computed:     true,
						ForceNew:     true,
						ValidateFunc: commonids.ValidateSubnetID,
					},
				},
			},
		},

		"version": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"id": {
						Type:     pluginsdk.TypeString,
						Required: true,
						ValidateFunc: validation.StringMatch(
							regexp.MustCompile(`^\d+\.\d+\.\d+`),
							"must be specified as X.Y.Z with optional pre-release",
						),
					},
					"channel_group": {
						Type:     pluginsdk.TypeString,
						Optional: true,
						Default:  "stable",
						ValidateFunc: validation.StringInSlice([]string{
							"nightly",
							"candidate",
							"fast",
							"stable",
						}, false),
					},
				},
			},
		},

		"auto_repair": {
			Type:     pluginsdk.TypeBool,
			Optional: true,
			ForceNew: true,
			Default:  true,
		},

		"auto_scaling": {
			Type:          pluginsdk.TypeList,
			Optional:      true,
			MaxItems:      1,
			ConflictsWith: []string{"replicas"},
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"max": {
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IntAtLeast(0),
					},
					"min": {
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IntAtLeast(0),
					},
				},
			},
		},

		"labels": {
			Type:     pluginsdk.TypeMap,
			Optional: true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"node_drain_timeout_minutes": {
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			Default:      0,
			ValidateFunc: validation.IntBetween(0, 10080),
		},

		"replicas": {
			Type:          pluginsdk.TypeInt,
			Optional:      true,
			Default:       0,
			ValidateFunc:  validation.IntAtLeast(0),
			ConflictsWith: []string{"auto_scaling"},
		},

		"taints": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"effect": {
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(nodepools.PossibleValuesForEffect(), false),
					},
					"key": {
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"value": {
						Type:     pluginsdk.TypeString,
						Optional: true,
					},
				},
			},
		},

		"tags": commonschema.Tags(),
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}
