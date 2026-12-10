// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package subscription_template_deployment

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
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
		Description: "Use this data source to access information about an existing Subscription Template Deployment.",
		Read:        dataSourceSubscriptionTemplateDeploymentRead,
		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},
		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of this Subscription Template Deployment.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.TemplateDeploymentName,
				},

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

func dataSourceSubscriptionTemplateDeploymentRead(d *pluginsdk.ResourceData, meta any) error {
	client := resourceclient.From(meta).LegacyDeploymentsClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForCreate(meta, d)
	defer cancel()

	id := deployments.NewProviderDeploymentID(subscriptionId, d.Get("name").(string))

	resp, err := client.GetAtSubscriptionScope(ctx, id.DeploymentName)
	if err != nil {
		if response.WasNotFound(resp.Response.Response) {
			return fmt.Errorf("template %s in subscription %s was not found", id.DeploymentName, subscriptionId)
		}

		return fmt.Errorf("retrieving Subscription Template Deployment %q: %+v", id.DeploymentName, err)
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
