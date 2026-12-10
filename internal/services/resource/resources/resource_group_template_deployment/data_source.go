// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package resource_group_template_deployment

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/resources/2023-07-01/deployments"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	resourceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/resource/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/resource/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/resource/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Resource Group Template Deployment.",
		Read:        dataSourceResourceGroupTemplateDeploymentRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of this Resource Group Template Deployment.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.TemplateDeploymentName,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				// Computed
				"output_content": {
					Description: "The JSON Content of the Outputs of the ARM Template Deployment.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					// NOTE:  outputs can be strings, ints, objects etc - whilst using a nested object was considered
					// parsing the JSON using `jsondecode` allows the users to interact with/map objects as required
				},
			}
		}),
	}
}

func dataSourceResourceGroupTemplateDeploymentRead(d *pluginsdk.ResourceData, meta any) error {
	client := resourceclient.From(meta).LegacyDeploymentsClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	resourceGroupName := d.Get("resource_group_name").(string)
	deploymentName := d.Get("name").(string)
	id := deployments.NewResourceGroupProviderDeploymentID(subscriptionId, resourceGroupName, deploymentName)

	resp, err := client.Get(ctx, id.ResourceGroupName, id.DeploymentName)
	if err != nil {
		if response.WasNotFound(resp.Response.Response) {
			return fmt.Errorf("template %s in resource Group %s was not found", deploymentName, resourceGroupName)
		}

		return fmt.Errorf("retrieving Template Deployment %q (Resource Group %q): %+v", id.DeploymentName, id.ResourceGroupName, err)
	}

	d.SetId(id.ID())

	if props := resp.Properties; props != nil {
		flattenedOutputs, err := helpers.FlattenTemplateDeploymentBody(props.Outputs)
		if err != nil {
			return fmt.Errorf("flattening `output_content`: %+v", err)
		}
		return d.Set("output_content", flattenedOutputs)
	}

	return nil
}
