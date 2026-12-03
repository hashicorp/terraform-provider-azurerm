// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package api_management_api_tag

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/apimanagement/2023-05-01-preview/api"
	"github.com/hashicorp/go-azure-sdk/resource-manager/apimanagement/2023-05-01-preview/apitag"
	"github.com/hashicorp/go-azure-sdk/resource-manager/apimanagement/2023-05-01-preview/tag"
	"github.com/hashicorp/terraform-provider-azurerm/helpers/tf"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	apimanagementclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/apimanagement/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceApiManagementApiTagCreate(d *pluginsdk.ResourceData, meta any) error {
	subscriptionId := account.From(meta).SubscriptionId
	tagClient := apimanagementclient.From(meta).TagClient
	client := apimanagementclient.From(meta).ApiTagClient
	ctx, cancel := timeouts.ForCreate(meta, d)
	defer cancel()

	apiId, err := api.ParseApiID(d.Get("api_id").(string))
	if err != nil {
		return err
	}

	tagId := tag.NewTagID(subscriptionId, apiId.ResourceGroupName, apiId.ServiceName, d.Get("name").(string))

	id := apitag.NewApiTagID(subscriptionId, apiId.ResourceGroupName, apiId.ServiceName, apiId.ApiId, d.Get("name").(string))

	if !features.From(meta).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
		tagExists, err := tagClient.Get(ctx, tagId)
		if err != nil {
			if !response.WasNotFound(tagExists.HttpResponse) {
				return fmt.Errorf("checking for presence of Tag %q: %+v", id, err)
			}
		}

		tagAssignmentExist, err := client.TagGetByApi(ctx, id)
		if err != nil {
			if !response.WasNotFound(tagAssignmentExist.HttpResponse) {
				return fmt.Errorf("checking for presence of Tag Assignment %q: %+v", id, err)
			}
		}

		if !response.WasNotFound(tagAssignmentExist.HttpResponse) {
			return tf.ImportAsExistsError("azurerm_api_management_api_tag", id.ID())
		}
	}

	if _, err := client.TagAssignToApi(ctx, id); err != nil {
		return fmt.Errorf("assigning to Api %q: %+v", id, err)
	}

	d.SetId(id.ID())

	return resourceApiManagementApiTagRead(d, meta)
}
