// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package management_group_template_deployment

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	mgParse "github.com/hashicorp/terraform-provider-azurerm/internal/services/managementgroup/parse"
	mgValidate "github.com/hashicorp/terraform-provider-azurerm/internal/services/managementgroup/validate"
	resourceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/resource/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/resource/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/resource/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/resource/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Management Group Template Deployment.",
		Read:        dataSourceManagementGroupTemplateDeploymentRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		Schema: map[string]*pluginsdk.Schema{
			"name": {
				Description:  "The name of this Management Group Template Deployment.",
				Type:         pluginsdk.TypeString,
				Required:     true,
				ValidateFunc: validate.TemplateDeploymentName,
			},

			"management_group_id": {
				Description:  "The ID of the Management Group to which this template was applied.",
				Type:         pluginsdk.TypeString,
				Required:     true,
				ValidateFunc: mgValidate.ManagementGroupID,
			},

			// Computed
			"output_content": {
				Description: "The JSON Content of the Outputs of the ARM Template Deployment.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
				// NOTE:  outputs can be strings, ints, objects etc - whilst using a nested object was considered
				// parsing the JSON using `jsondecode` allows the users to interact with/map objects as required
			},
		},
	}
}

func dataSourceManagementGroupTemplateDeploymentRead(d *schema.ResourceData, meta any) error {
	client := resourceclient.From(meta).LegacyDeploymentsClient
	ctx, cancel := timeouts.ForRead(account.StopContext(meta), d)
	defer cancel()

	managementGroupId := d.Get("management_group_id").(string)
	deploymentName := d.Get("name").(string)

	mgmtGroupId, err := mgParse.ManagementGroupID(managementGroupId)
	if err != nil {
		return err
	}

	resp, err := client.GetAtManagementGroupScope(ctx, mgmtGroupId.Name, deploymentName)
	if err != nil {
		if response.WasNotFound(resp.Response.Response) {
			return fmt.Errorf("deployment %s in Management Group %s was not found", deploymentName, managementGroupId)
		}

		return fmt.Errorf("retrieving Management Group Template Deployment %s in management group %s: %+v", deploymentName, managementGroupId, err)
	}

	templateId, err := parse.ManagementGroupTemplateDeploymentID(*resp.ID)
	if err != nil {
		return err
	}

	d.SetId(templateId.ID())

	if props := resp.Properties; props != nil {
		flattenedOutputs, err := helpers.FlattenTemplateDeploymentBody(props.Outputs)
		if err != nil {
			return fmt.Errorf("flattening `output_content`: %+v", err)
		}
		return d.Set("output_content", flattenedOutputs)
	}

	return nil
}
