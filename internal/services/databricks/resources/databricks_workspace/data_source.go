// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package databricks_workspace

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/databricks/2026-01-01/workspaces"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	databricksclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/databricks/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Databricks Workspace.",
		Read:        dataSourceDatabricksWorkspaceRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of the Databricks Workspace.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"sku": {
					Description: "SKU of this Databricks Workspace.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"workspace_id": {
					Description: "Unique ID of this Databricks Workspace in Databricks management plane.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"workspace_url": {
					Description: "URL this Databricks Workspace is accessible on.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"managed_disk_identity": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"principal_id": {
								Description: "The principal UUID for the internal databricks disks identity needed to provide access to the workspace for enabling Customer Managed Keys.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
								Sensitive:   true,
							},

							"tenant_id": {
								Description: "The UUID of the tenant where the internal databricks disks identity was created.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
								Sensitive:   true,
							},

							"type": {
								Description: "The type of the internal databricks disk identity.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"storage_account_identity": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"principal_id": {
								Description: "The principal UUID for the internal databricks Storage Account needed to provide access to the workspace for enabling Customer Managed Keys.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
								Sensitive:   true,
							},

							"tenant_id": {
								Description: "The UUID of the tenant where the internal databricks Storage Account was created.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
								Sensitive:   true,
							},

							"type": {
								Description: "The type of the internal databricks Storage Account.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"enhanced_security_compliance": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"automatic_cluster_update_enabled": {
								Description: "Whether automatic cluster updates for this workspace is enabled.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},
							"compliance_security_profile_enabled": {
								Description: "Whether compliance security profile for this workspace is enabled.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},
							"compliance_security_profile_standards": {
								Description: "A list of standards enforced on this workspace.",
								Type:        pluginsdk.TypeSet,
								Computed:    true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
								},
							},
							"enhanced_security_monitoring_enabled": {
								Description: "Whether enhanced security monitoring for this workspace is enabled.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},
						},
					},
				},

				"custom_parameters": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"machine_learning_workspace_id": {
								Description: "The ID of an Azure Machine Learning Workspace to link with Databricks Workspace.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"nat_gateway_name": {
								Description: "Name of the NAT gateway for Secure Cluster Connectivity (No Public IP) workspace subnets (only for workspace with managed Virtual Network).",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"no_public_ip": {
								Description: "Whether public IP Addresses are not allowed.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},
							"private_subnet_name": {
								Description: "The name of the Private Subnet within the Virtual Network.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"public_ip_name": {
								Description: "Name of the Public IP for No Public IP workspace with managed Virtual Network.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"public_subnet_name": {
								Description: "The name of the Public Subnet within the Virtual Network.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"storage_account_name": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},
							"storage_account_sku_name": {
								Description: "Storage Account SKU name.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"virtual_network_id": {
								Description: "The ID of a Virtual Network where this Databricks Cluster should be created.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"vnet_address_prefix": {
								Description: "Address prefix for Managed Virtual Network.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"tags": commonschema.Tags(),
			}
		}),
	}
}

// This functions is used to Flatten the custom parameters in data source.
// It is similar to flattenWorkspaceCustomParameters but does not return the backend address pool ID.
// It also omits the public and private subnet NSG association IDs since they are not available in API.
func flattenWorkspaceCustomParametersForDataSource(input *workspaces.WorkspaceCustomParameters) []any {
	if input == nil {
		return []any{}
	}

	parameters := make(map[string]any)

	if v := input.AmlWorkspaceId; v != nil {
		parameters["machine_learning_workspace_id"] = v.Value
	}

	if v := input.NatGatewayName; v != nil {
		parameters["nat_gateway_name"] = v.Value
	}

	if v := input.EnableNoPublicIP; v != nil {
		parameters["no_public_ip"] = v.Value
	}

	if v := input.CustomPrivateSubnetName; v != nil {
		parameters["private_subnet_name"] = v.Value
	}

	if v := input.PublicIPName; v != nil {
		parameters["public_ip_name"] = v.Value
	}

	if v := input.CustomPublicSubnetName; v != nil {
		parameters["public_subnet_name"] = v.Value
	}

	if v := input.StorageAccountName; v != nil {
		parameters["storage_account_name"] = v.Value
	}

	if v := input.StorageAccountSkuName; v != nil {
		parameters["storage_account_sku_name"] = v.Value
	}

	if v := input.CustomVirtualNetworkId; v != nil {
		parameters["virtual_network_id"] = v.Value
	}

	if v := input.VnetAddressPrefix; v != nil {
		parameters["vnet_address_prefix"] = v.Value
	}

	return []any{parameters}
}

func dataSourceDatabricksWorkspaceRead(d *pluginsdk.ResourceData, meta any) error {
	client := databricksclient.From(meta).WorkspacesClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := workspaces.NewWorkspaceID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.WorkspaceName)
	d.Set("resource_group_name", id.ResourceGroupName)
	if model := resp.Model; model != nil {
		if sku := resp.Model.Sku; sku != nil {
			d.Set("sku", sku.Name)
		}
		d.Set("workspace_id", model.Properties.WorkspaceId)
		if err := d.Set("storage_account_identity", flattenWorkspaceManagedIdentity(model.Properties.StorageAccountIdentity)); err != nil {
			return fmt.Errorf("setting `storage_account_identity`: %+v", err)
		}
		if err := d.Set("managed_disk_identity", flattenWorkspaceManagedIdentity(model.Properties.ManagedDiskIdentity)); err != nil {
			return fmt.Errorf("setting `managed_disk_identity`: %+v", err)
		}
		d.Set("workspace_url", model.Properties.WorkspaceURL)
		d.Set("location", location.Normalize(model.Location))
		if err := d.Set("enhanced_security_compliance", flattenWorkspaceEnhancedSecurity(model.Properties.EnhancedSecurityCompliance)); err != nil {
			return fmt.Errorf("setting `enhanced_security_compliance`: %+v", err)
		}

		if err := d.Set("custom_parameters", flattenWorkspaceCustomParametersForDataSource(model.Properties.Parameters)); err != nil {
			return fmt.Errorf("setting `custom_parameters`: %+v", err)
		}

		return tags.FlattenAndSet(d, model.Tags)
	}
	return nil
}
