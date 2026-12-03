// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package api_management_subscription

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/apimanagement/2023-05-01-preview/subscription"
	apimanagementclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/apimanagement/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceApiManagementSubscriptionDelete(d *pluginsdk.ResourceData, meta any) error {
	client := apimanagementclient.From(meta).SubscriptionsClient
	ctx, cancel := timeouts.ForDelete(meta, d)
	defer cancel()

	id, err := subscription.ParseSubscriptions2ID(d.Id())
	if err != nil {
		return err
	}

	if resp, err := client.Delete(ctx, *id, subscription.DeleteOperationOptions{}); err != nil {
		if !response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("deleting %s: %+v", *id, err)
		}
	}

	return nil
}
