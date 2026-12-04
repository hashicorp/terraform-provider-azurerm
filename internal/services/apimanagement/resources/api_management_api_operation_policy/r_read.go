// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package api_management_api_operation_policy

import (
	"fmt"
	"html"
	"log"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/apimanagement/2022-08-01/apioperationpolicy"
	apimanagementclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/apimanagement/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/apimanagement/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceApiManagementAPIOperationPolicyRead(d *pluginsdk.ResourceData, meta any) error {
	client := apimanagementclient.From(meta).ApiOperationPoliciesClient
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id, err := apioperationpolicy.ParseOperationID(d.Id())
	if err != nil {
		return err
	}

	resp, err := client.Get(ctx, *id, apioperationpolicy.GetOperationOptions{Format: pointer.To(apioperationpolicy.PolicyExportFormatXml)})
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			log.Printf("[DEBUG] %s was not found - removing from state!", *id)
			d.SetId("")
			return nil
		}

		return fmt.Errorf("making Read request for %s: %+v", *id, err)
	}

	return resourceApiManagementAPIOperationPolicyFlatten(d, id, resp.Model)
}

func resourceApiManagementAPIOperationPolicyFlatten(d *pluginsdk.ResourceData, id *apioperationpolicy.OperationId, model *apioperationpolicy.PolicyContract) error {
	d.Set("resource_group_name", id.ResourceGroupName)
	d.Set("api_management_name", id.ServiceName)
	d.Set("api_name", helpers.GetApiName(id.ApiId))
	d.Set("operation_id", id.OperationId)

	if model != nil {
		if props := model.Properties; props != nil {
			// when you submit an `xml_link` to the API, the API downloads this link and stores it as `xml_content`
			// as such there is no way to set `xml_link` and we'll let Terraform handle it
			d.Set("xml_content", html.UnescapeString(props.Value))
		}
	}

	return pluginsdk.SetResourceIdentityData(d, id)
}
