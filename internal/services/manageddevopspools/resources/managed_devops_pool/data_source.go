// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package managed_devops_pool

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/devcenter/2025-02-01/projects"
	"github.com/hashicorp/go-azure-sdk/resource-manager/devopsinfrastructure/2026-06-02/pools"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	manageddevopspoolsclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/manageddevopspools/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/manageddevopspools/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

var _ sdk.DataSource = DataSource{}

type DataSource struct{}

type ManagedDevOpsPoolDataSourceModel struct {
	DevCenterProjectId           string                                      `tfschema:"dev_center_project_id"`
	VirtualMachineScaleSetFabric []helpers.VirtualMachineScaleSetFabricModel `tfschema:"virtual_machine_scale_set_fabric"`
	Identity                     []identity.ModelUserAssigned                `tfschema:"identity"`
	Location                     string                                      `tfschema:"location"`
	MaximumConcurrency           int64                                       `tfschema:"maximum_concurrency"`
	Name                         string                                      `tfschema:"name"`
	AzureDevOpsOrganization      []helpers.AzureDevOpsOrganizationModel      `tfschema:"azure_devops_organization"`
	ResourceGroupName            string                                      `tfschema:"resource_group_name"`
	WorkFolder                   string                                      `tfschema:"work_folder"`
	Tags                         map[string]string                           `tfschema:"tags"`
	StatefulAgent                []helpers.StatefulAgentModel                `tfschema:"stateful_agent"`
	StatelessAgent               []helpers.StatelessAgentModel               `tfschema:"stateless_agent"`
}

func (DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name of this Managed DevOps Pool.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringMatch(
				regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9-.]{1,42}[a-zA-Z0-9-]$`),
				"`name` can only include alphanumeric characters, periods (.) and hyphens (-). It must also start with alphanumeric characters and cannot end with periods (.) and length between 3 and 44.",
			),
		},

		"resource_group_name": commonschema.ResourceGroupNameForDataSource(),
	}
}

func (DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"location": commonschema.LocationComputed(),

		"azure_devops_organization": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"organization": {
						Type:     pluginsdk.TypeList,
						Computed: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"parallelism": {
									Description: "Maximum number of machines in this organization out of the `maximum_concurrency` of the pool.",
									Type:        pluginsdk.TypeInt,
									Computed:    true,
								},

								"projects": {
									Description: "A list of projects in which the pool should be created.",
									Type:        pluginsdk.TypeList,
									Computed:    true,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},

								"url": {
									Description: "The URL of the Azure DevOps organization.",
									Type:        pluginsdk.TypeString,
									Computed:    true,
								},
							},
						},
					},

					"permission": {
						Type:     pluginsdk.TypeList,
						Computed: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"kind": {
									Description: "The type of Azure DevOps pool permission.",
									Type:        pluginsdk.TypeString,
									Computed:    true,
								},

								"administrator_account": {
									Type:     pluginsdk.TypeList,
									Computed: true,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"groups": {
												Description: "A list of group email addresses.",
												Type:        pluginsdk.TypeList,
												Computed:    true,
												Elem: &pluginsdk.Schema{
													Type: pluginsdk.TypeString,
												},
											},

											"users": {
												Description: "A list of user email addresses.",
												Type:        pluginsdk.TypeList,
												Computed:    true,
												Elem: &pluginsdk.Schema{
													Type: pluginsdk.TypeString,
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

		"dev_center_project_id": {
			Description: "The ID of the Dev Center Project.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"identity": commonschema.UserAssignedIdentityComputed(),

		"maximum_concurrency": {
			Description: "The maximum number of agents that can be created.",
			Type:        pluginsdk.TypeInt,
			Computed:    true,
		},

		"stateful_agent": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"grace_period_time_span": {
						Description: "The amount of time an agent in a `stateful` pool waits for new jobs before shutting down after all current and queued jobs are complete.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"maximum_agent_lifetime": {
						Description: "The maximum duration an agent in a `stateful` pool can run before it is shut down and discarded.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"manual_resource_prediction": manualResourcePredictionSchemaComputed(),

					"automatic_resource_prediction": automaticResourcePredictionSchemaComputed(),
				},
			},
		},

		"stateless_agent": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"manual_resource_prediction": manualResourcePredictionSchemaComputed(),

					"automatic_resource_prediction": automaticResourcePredictionSchemaComputed(),
				},
			},
		},

		"virtual_machine_scale_set_fabric": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"image": {
						Type:     pluginsdk.TypeList,
						Computed: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"aliases": {
									Description: "A list of image aliases.",
									Type:        pluginsdk.TypeList,
									Computed:    true,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},

								"buffer": {
									Description: "The percentage of the buffer allocated to this image.",
									Type:        pluginsdk.TypeString,
									Computed:    true,
								},

								"id": {
									Description: "The resource ID of the image.",
									Type:        pluginsdk.TypeString,
									Computed:    true,
								},

								"well_known_image_name": {
									Description: "The image name from a well-known set of images made available to customers.",
									Type:        pluginsdk.TypeString,
									Computed:    true,
								},
							},
						},
					},

					"security": {
						Type:     pluginsdk.TypeList,
						Computed: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"interactive_logon_enabled": {
									Description: "Whether the agent runs in interactive mode.",
									Type:        pluginsdk.TypeBool,
									Computed:    true,
								},

								"key_vault_management": {
									Type:     pluginsdk.TypeList,
									Computed: true,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"certificate_store_location": {
												Description: "The location where the certificates are stored.",
												Type:        pluginsdk.TypeString,
												Computed:    true,
											},

											"certificate_store_name": {
												Description: "The certificate store name.",
												Type:        pluginsdk.TypeString,
												Computed:    true,
											},

											"key_export_enabled": {
												Description: "Whether the keys of the certificates are exportable.",
												Type:        pluginsdk.TypeBool,
												Computed:    true,
											},

											"key_vault_certificate_ids": {
												Description: "A list of certificates installed on the machines in the Managed DevOps Pool.",
												Type:        pluginsdk.TypeList,
												Computed:    true,
												Elem: &pluginsdk.Schema{
													Type: pluginsdk.TypeString,
												},
											},
										},
									},
								},
							},
						},
					},

					"sku_name": {
						Description: "The Azure SKU of the machines in the pool.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"agent_sizes": {
						Type:     pluginsdk.TypeList,
						Computed: true,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},

					"os_disk_storage_account_type": {
						Description: "The Storage Account type for the OS disk.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"storage": {
						Type:     pluginsdk.TypeList,
						Computed: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"caching": {
									Description: "The type of caching for the data disk.",
									Type:        pluginsdk.TypeString,
									Computed:    true,
								},

								"disk_size_in_gb": {
									Description: "The initial disk size in gigabytes.",
									Type:        pluginsdk.TypeInt,
									Computed:    true,
								},

								"drive_letter": {
									Description: "The drive letter for the data disk.",
									Type:        pluginsdk.TypeString,
									Computed:    true,
								},

								"storage_account_type": {
									Description: "The Storage Account type of the data disk.",
									Type:        pluginsdk.TypeString,
									Computed:    true,
								},
							},
						},
					},

					"subnet_id": {
						Description: "The ID of the subnet associated with the Managed DevOps Pool.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"work_folder": {
			Description: "The work folder for every agent in the pool.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"tags": commonschema.TagsDataSource(),
	}
}

func (DataSource) ModelObject() any {
	return &ManagedDevOpsPoolDataSourceModel{}
}

func (DataSource) ResourceType() string {
	return "azurerm_managed_devops_pool"
}

func (DataSource) Description() string {
	return "Use this data source to access information about an existing Managed DevOps Pool."
}

func (DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := manageddevopspoolsclient.From(metadata.Client).PoolsClient

			subscriptionId := account.From(metadata.Client).SubscriptionId

			var state ManagedDevOpsPoolDataSourceModel
			if err := metadata.Decode(&state); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			id := pools.NewPoolID(subscriptionId, state.ResourceGroupName, state.Name)

			resp, err := client.Get(ctx, id)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return fmt.Errorf("%s was not found", id)
				}

				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			metadata.SetID(id)

			if model := resp.Model; model != nil {
				state.Location = location.Normalize(model.Location)
				state.Tags = pointer.From(model.Tags)

				if model.Identity != nil {
					flattenedIdentity, err := identity.FlattenLegacySystemAndUserAssignedMapToModel(model.Identity)
					if err != nil {
						return fmt.Errorf("flattening `identity`: %+v", err)
					}

					if len(flattenedIdentity) > 0 {
						state.Identity = []identity.ModelUserAssigned{
							{
								Type:        flattenedIdentity[0].Type,
								IdentityIds: flattenedIdentity[0].IdentityIds,
							},
						}
					}
				}

				if props := model.Properties; props != nil {
					devCenterProjectId, err := projects.ParseProjectID(pointer.From(props.DevCenterProjectResourceId))
					if err != nil {
						return err
					}

					state.DevCenterProjectId = devCenterProjectId.ID()
					state.MaximumConcurrency = props.MaximumConcurrency

					if agentProfile := props.AgentProfile; agentProfile != nil {
						if stateful, ok := agentProfile.(pools.Stateful); ok {
							state.StatefulAgent = flattenStatefulAgentToModel(stateful)
						} else if stateless, ok := agentProfile.(pools.StatelessAgentProfile); ok {
							state.StatelessAgent = flattenStatelessAgentToModel(stateless)
						}
					}

					if organizationProfile := props.OrganizationProfile; organizationProfile != nil {
						if azureDevOpsOrg, ok := organizationProfile.(pools.AzureDevOpsOrganizationProfile); ok {
							state.AzureDevOpsOrganization = flattenAzureDevOpsOrganizationToModel(azureDevOpsOrg)
						}
					}

					if fabricProfile := props.FabricProfile; fabricProfile != nil {
						if vmssFabric, ok := fabricProfile.(pools.VMSSFabricProfile); ok {
							state.VirtualMachineScaleSetFabric = flattenVirtualMachineScaleSetFabricToModel(vmssFabric)
						}
					}

					if runtimeConfig := props.RuntimeConfiguration; runtimeConfig != nil {
						state.WorkFolder = pointer.From(runtimeConfig.WorkFolder)
					}
				}
			}

			return metadata.Encode(&state)
		},
	}
}
