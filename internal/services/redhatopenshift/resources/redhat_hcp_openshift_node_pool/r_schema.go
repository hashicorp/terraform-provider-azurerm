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
			Description: "The name of the node pool. Must be between 1 and 15 characters in length.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringMatch(
				regexp.MustCompile(`^[a-zA-Z]([-a-zA-Z0-9]{0,13}[a-zA-Z0-9])?$`),
				"must begin with a letter, end with a letter or number, contain only letters, numbers and hyphens, and be between 1 and 15 characters in length",
			),
		},

		"redhat_hcp_openshift_cluster_id": commonschema.ResourceIDReferenceRequiredForceNew(
			&hcpopenshiftclusters.HcpOpenShiftClusterId{},
			"Azure Red Hat OpenShift with Hosted Control Planes cluster",
		),

		"platform": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"os_disk": {
						Type:     pluginsdk.TypeList,
						Required: true,
						ForceNew: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"disk_encryption_set_id": {
									Description:  "The Azure resource ID of the disk encryption set to use.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ValidateFunc: commonids.ValidateDiskEncryptionSetID,
								},
								"disk_storage_account_type": {
									Description:  "The storage account type.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									Default:      nodepools.DiskStorageAccountTypePremiumLRS,
									ValidateFunc: validation.StringInSlice(nodepools.PossibleValuesForDiskStorageAccountType(), false),
								},
								"disk_type": {
									Description:  "The disk type.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									Default:      nodepools.OsDiskTypeManaged,
									ValidateFunc: validation.StringInSlice(nodepools.PossibleValuesForOsDiskType(), false),
								},
								"size_in_gb": {
									Description:  "The OS disk size in GiB.",
									Type:         pluginsdk.TypeInt,
									Optional:     true,
									Default:      64,
									ValidateFunc: validation.IntAtLeast(1),
								},
							},
						},
					},
					"vm_size": {
						Description:  "The size of the virtual machines.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ForceNew:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"availability_zone": {
						Description:  "The availability zone for the nodes.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ForceNew:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"encryption_at_host_enabled": {
						Description: "Whether host encryption is enabled.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						ForceNew:    true,
						Default:     false,
					},
					"subnet_id": {
						Description: "The subnet ID for the nodes.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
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
						Description: "The OpenShift version in `X.Y.Z` format with an optional pre-release suffix.",
						Type:        pluginsdk.TypeString,
						Required:    true,
						ValidateFunc: validation.StringMatch(
							regexp.MustCompile(`^\d+\.\d+\.\d+`),
							"must be specified as X.Y.Z with optional pre-release",
						),
					},
					"channel_group": {
						Description: "The channel group.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						Default:     "stable",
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

		"auto_repair_enabled": {
			Description: "Whether automatic node repair is enabled.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
			Default:     true,
		},

		"auto_scaling": {
			Type:          pluginsdk.TypeList,
			Optional:      true,
			MaxItems:      1,
			ConflictsWith: []string{"replicas"},
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"max": {
						Description:  "The maximum number of nodes, at least `0` and not less than `min`. Must not exceed `200` when `platform.availability_zone` is not specified. There is no upper limit when `platform.availability_zone` is specified.",
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IntAtLeast(0),
					},
					"min": {
						Description:  "The minimum number of nodes, at least `0`. Must not exceed `200` when `platform.availability_zone` is not specified. There is no upper limit when `platform.availability_zone` is specified.",
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IntAtLeast(0),
					},
				},
			},
		},

		"labels": {
			Description: "A mapping of Kubernetes labels to assign to nodes.",
			Type:        pluginsdk.TypeMap,
			Optional:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"node_drain_timeout_in_minutes": {
			Description:  "The node drain timeout in minutes.",
			Type:         pluginsdk.TypeInt,
			Optional:     true,
			Default:      0,
			ValidateFunc: validation.IntBetween(0, 10080),
		},

		"replicas": {
			Description:   "The number of nodes.",
			Type:          pluginsdk.TypeInt,
			Optional:      true,
			Default:       0,
			ValidateFunc:  validation.IntAtLeast(0),
			ConflictsWith: []string{"auto_scaling"},
		},

		"taint": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"effect": {
						Description:  "The effect.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(nodepools.PossibleValuesForEffect(), false),
					},
					"key": {
						Description:  "The taint key.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"value": {
						Description: "The taint value.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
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
