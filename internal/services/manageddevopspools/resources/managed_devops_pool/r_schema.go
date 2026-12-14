// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package managed_devops_pool

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"errors"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/keyvault"
	"github.com/hashicorp/go-azure-sdk/resource-manager/devcenter/2025-02-01/projects"
	"github.com/hashicorp/go-azure-sdk/resource-manager/devopsinfrastructure/2026-06-02/pools"
	"github.com/hashicorp/terraform-provider-azurerm/helpers/azure"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/manageddevopspools/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name which should be used for this Managed DevOps Pool. The name must be between 3 and 44 characters, can only include alphanumeric characters, periods (`.`) and hyphens (`-`), must start with an alphanumeric character and cannot end with a period (`.`).",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			ValidateFunc: validation.All(
				validation.StringMatch(
					regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9-.]{1,42}[a-zA-Z0-9-]$`),
					"`name` can only include alphanumeric characters, periods (.) and hyphens (-). It must also start with alphanumeric characters and cannot end with periods (.) and length between 3 and 44.",
				),
			),
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"location": commonschema.Location(),

		"azure_devops_organization": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"organization": {
						Type:     pluginsdk.TypeList,
						Required: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"url": {
									Description: "The Azure DevOps organization URL in which the pool should be created. It must end with a letter or number.",
									Type:        pluginsdk.TypeString,
									Required:    true,
									ValidateFunc: validation.All(
										validation.IsURLWithHTTPS,
										validation.StringMatch(
											regexp.MustCompile(`[a-zA-Z0-9]$`),
											"url must end with a letter or number",
										),
									),
								},

								// There's an issue with API that if parallelism is omitted, it's always set to `0` instead of being computed dynamically.
								// To workaround this, mark it as Required which is also consistent with portal behaviour.
								// Relevant GH issue: https://github.com/Azure/azure-rest-api-specs/issues/40986
								"parallelism": {
									Description:  "How many machines can be created at maximum in this organization out of the `maximum_concurrency` of the pool.",
									Type:         pluginsdk.TypeInt,
									Required:     true,
									ValidateFunc: validation.IntBetween(1, 10000),
								},

								"projects": {
									Description: "List of projects in which the pool should be created.",
									Type:        pluginsdk.TypeList,
									Optional:    true,
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeString,
										ValidateFunc: validate.ProjectName,
									},
								},
							},
						},
					},

					"permission": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						ForceNew: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"kind": {
									Description:  "The permission kind, indicating who has admin permissions to the Azure DevOps pool.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ForceNew:     true,
									ValidateFunc: validation.StringInSlice(pools.PossibleValuesForAzureDevOpsPermissionType(), false),
								},

								"administrator_account": {
									Description: "This block is only valid when `kind` is set to `SpecificAccounts`.",
									Type:        pluginsdk.TypeList,
									Optional:    true,
									ForceNew:    true,
									MaxItems:    1,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"groups": {
												Description:  "A list of group email addresses.",
												Type:         pluginsdk.TypeList,
												Optional:     true,
												ForceNew:     true,
												AtLeastOneOf: []string{"azure_devops_organization.0.permission.0.administrator_account.0.groups", "azure_devops_organization.0.permission.0.administrator_account.0.users"},
												Elem: &pluginsdk.Schema{
													Type:         pluginsdk.TypeString,
													ValidateFunc: validation.IsEmailAddress,
												},
											},

											"users": {
												Description:  "A list of user email addresses.",
												Type:         pluginsdk.TypeList,
												Optional:     true,
												ForceNew:     true,
												AtLeastOneOf: []string{"azure_devops_organization.0.permission.0.administrator_account.0.groups", "azure_devops_organization.0.permission.0.administrator_account.0.users"},
												Elem: &pluginsdk.Schema{
													Type:         pluginsdk.TypeString,
													ValidateFunc: validation.IsEmailAddress,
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
		},

		"dev_center_project_id": commonschema.ResourceIDReferenceRequired(&projects.ProjectId{}, "Dev Center Project"),

		"maximum_concurrency": {
			Description:  "How many resources can there be created at any given time.",
			Type:         pluginsdk.TypeInt,
			Required:     true,
			ValidateFunc: validation.IntBetween(1, 10000),
		},

		"virtual_machine_scale_set_fabric": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"image": {
						Type:     pluginsdk.TypeList,
						Required: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"aliases": {
									Description: "List of aliases to reference the image by.",
									Type:        pluginsdk.TypeList,
									Optional:    true,
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeString,
										ValidateFunc: validation.StringIsNotEmpty,
									},
								},

								"buffer": {
									Description: "The percentage of the buffer to be allocated to this image.",
									Type:        pluginsdk.TypeString,
									Optional:    true,
									Default:     "*",
									ValidateFunc: validation.StringMatch(
										regexp.MustCompile(`^(?:\*|[0-9][0-9]?|100)$`),
										`Buffer must be "*" or value between 0 and 100.`,
									),
								},

								"id": {
									Description:  "The resource ID of the image.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ValidateFunc: azure.ValidateResourceID,
								},

								"well_known_image_name": {
									Description:  "The image to use from a well-known set of images made available to customers.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},
							},
						},
					},

					"sku_name": {
						Description:  "The Azure SKU name of the machines in the pool.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					// Naming according to portal
					"agent_sizes": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MinItems: 1,
						MaxItems: 5,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validation.StringIsNotEmpty,
						},
					},

					"os_disk_storage_account_type": {
						Description:  "The Storage Account type for the OS disk.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      string(pools.OsDiskStorageAccountTypeStandard),
						ValidateFunc: validation.StringInSlice(pools.PossibleValuesForOsDiskStorageAccountType(), false),
					},

					"subnet_id": {
						Description:  "The subnet ID on which to put all machines created in the pool.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: commonids.ValidateSubnetID,
					},

					"security": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"interactive_logon_enabled": {
									Description: "Whether the agent should run in interactive mode.",
									Type:        pluginsdk.TypeBool,
									Optional:    true,
									Default:     false,
								},

								"key_vault_management": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									MaxItems: 1,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"key_export_enabled": {
												Description: "Whether the key of the certificates should be exportable.",
												Type:        pluginsdk.TypeBool,
												Optional:    true,
												Default:     false,
											},

											"key_vault_certificate_ids": {
												Description: "A list of `versionless_id` from Azure Key Vault Certificates to install on all machines in the pool.",
												Type:        pluginsdk.TypeList,
												Required:    true,
												Elem: &pluginsdk.Schema{
													Type:         pluginsdk.TypeString,
													ValidateFunc: keyvault.ValidateNestedItemID(keyvault.VersionTypeVersionless, keyvault.NestedItemTypeSecret),
												},
											},

											"certificate_store_location": {
												Description:  "Where to store certificates on the machine.",
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validation.StringIsNotEmpty,
											},

											"certificate_store_name": {
												Description:  "Name of the certificate store to use on the machine.",
												Type:         pluginsdk.TypeString,
												Optional:     true,
												ValidateFunc: validation.StringInSlice(pools.PossibleValuesForCertificateStoreNameOption(), false),
											},
										},
									},
								},
							},
						},
					},

					"storage": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"caching": {
									Description: "The type of caching for the data disk.",
									Type:        pluginsdk.TypeString,
									Optional:    true,
									ValidateFunc: validation.StringInSlice([]string{
										string(pools.CachingTypeReadOnly),
										string(pools.CachingTypeReadWrite),
									}, false),
								},

								"disk_size_in_gb": {
									Description:  "The initial disk size in gigabytes.",
									Type:         pluginsdk.TypeInt,
									Required:     true,
									ValidateFunc: validation.IntBetween(1, 32767),
								},

								"drive_letter": {
									Description: "The drive letter for the data disk.",
									Type:        pluginsdk.TypeString,
									Optional:    true,
									ValidateFunc: validation.StringMatch(
										regexp.MustCompile(`^[FGHIJKLMNOPQRSTUVWXYZfghijklmnopqrstuvwxyz]$`),
										"drive_letter must be a single letter and cannot be A, C, D, or E (case insensitive)",
									),
								},

								"storage_account_type": {
									Description:  "The Storage Account type of the data disk.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									Default:      pools.StorageAccountTypeStandardLRS,
									ValidateFunc: validation.StringInSlice(pools.PossibleValuesForStorageAccountType(), false),
								},
							},
						},
					},
				},
			},
		},

		"identity": commonschema.UserAssignedIdentityOptional(),

		"stateful_agent": {
			Type:         pluginsdk.TypeList,
			Optional:     true,
			MaxItems:     1,
			ExactlyOneOf: []string{"stateful_agent", "stateless_agent"},
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"grace_period_time_span": {
						Description:  "Configures the amount of time an agent in a `stateful` pool waits for new jobs before shutting down after all current and queued jobs are complete. The format for Grace Period is `dd.hh:mm:ss` or `hh:mm:ss`.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      "00:00:00",
						ValidateFunc: validate.AgentLifetime,
					},

					"maximum_agent_lifetime": {
						Description:  "Configures the maximum duration an agent in a `stateful` pool can run before it is shut down and discarded. The format for Max time to live for standby agents is `dd.hh:mm:ss` or `hh:mm:ss`.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      "7.00:00:00",
						ValidateFunc: validate.AgentLifetime,
					},

					"manual_resource_prediction": manualResourcePredictionSchema("stateful_agent.0"),

					"automatic_resource_prediction": automaticResourcePredictionSchema("stateful_agent.0"),
				},
			},
		},

		"stateless_agent": {
			Type:         pluginsdk.TypeList,
			Optional:     true,
			MaxItems:     1,
			ExactlyOneOf: []string{"stateful_agent", "stateless_agent"},
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"manual_resource_prediction": manualResourcePredictionSchema("stateless_agent.0"),

					"automatic_resource_prediction": automaticResourcePredictionSchema("stateless_agent.0"),
				},
			},
		},

		"work_folder": {
			Description:  "The work folder for every agent in the pool.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"tags": commonschema.Tags(),
	}
}

func (Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}

func (Resource) CustomizeDiff() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			var model ManagedDevOpsPoolModel
			if err := metadata.DecodeDiff(&model); err != nil {
				return fmt.Errorf("DecodeDiff: %+v", err)
			}

			if err := validateVirtualMachineScaleSetFabricImages(metadata, model.VirtualMachineScaleSetFabric); err != nil {
				return err
			}

			maxConcurrency := model.MaximumConcurrency

			for _, org := range model.AzureDevOpsOrganization {
				for _, perm := range org.Permission {
					if perm.Kind != string(pools.AzureDevOpsPermissionTypeSpecificAccounts) {
						if len(perm.AdministratorAccounts) > 0 {
							return fmt.Errorf("`administrator_account` must not be set when `permission` kind is `%s`", perm.Kind)
						}
					}
				}

				var parallelismSum int64
				for _, o := range org.Organizations {
					if o.Parallelism > 0 {
						parallelismSum += o.Parallelism
					}
				}
				if parallelismSum != maxConcurrency {
					return fmt.Errorf("the sum of `parallelism` across all organizations (%d) must equal `maximum_concurrency` (%d)", parallelismSum, maxConcurrency)
				}
			}

			for _, stateful := range model.StatefulAgent {
				for _, manualPredictions := range stateful.ManualResourcePrediction {
					if err := validateManualAgentCounts("stateful_agent", manualPredictions, maxConcurrency); err != nil {
						return err
					}
				}
			}

			for _, stateless := range model.StatelessAgent {
				for _, manualPredictions := range stateless.ManualResourcePrediction {
					if err := validateManualAgentCounts("stateless_agent", manualPredictions, maxConcurrency); err != nil {
						return err
					}
				}
			}

			if len(model.VirtualMachineScaleSetFabric) > 0 {
				if len(model.VirtualMachineScaleSetFabric[0].AgentSizes) > 0 && model.VirtualMachineScaleSetFabric[0].SkuName != "Mix" {
					return errors.New("`virtual_machine_scale_set_fabric.0.sku_name` property must be set to `Mix` when `virtual_machine_scale_set_fabric.0.agent_sizes` property is set")
				} else if len(model.VirtualMachineScaleSetFabric[0].AgentSizes) == 0 && model.VirtualMachineScaleSetFabric[0].SkuName == "Mix" {
					return errors.New("`virtual_machine_scale_set_fabric.0.agent_sizes` property must be set when `virtual_machine_scale_set_fabric.0.sku_name` property is set to `Mix`")
				}
			}

			return nil
		},
		Timeout: 5 * time.Minute,
	}
}
