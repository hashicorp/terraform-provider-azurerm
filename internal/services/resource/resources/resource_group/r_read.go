// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package resource_group

import (
	"fmt"
	"log"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients"
	resourceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/resource/client"
	providerTags "github.com/hashicorp/terraform-provider-azurerm/internal/tags"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceResourceGroupRead(d *pluginsdk.ResourceData, meta any) error {
	client := resourceclient.From(meta).ResourceGroupsClient
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id, err := commonids.ParseResourceGroupIDInsensitively(d.Id())
	if err != nil {
		return err
	}

	resp, err := client.Get(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			log.Printf("[INFO] Error reading resource group %q - removing from state", d.Id())
			d.SetId("")
			return nil
		}

		return fmt.Errorf("reading resource group: %+v", err)
	}

	if err := resourceResourceGroupFlatten(d, id, resp.Model); err != nil {
		return fmt.Errorf("encoding %s: %+v", id, err)
	}

	// Handle tag flattening and separation (tags_all with all tags, tags with only resource-specific)
	if model := resp.Model; model != nil {
		return providerTags.EnsureTagsAllReadSetFromStringMap(d, pointer.From(model.Tags), meta.(*clients.Client))
	}

	return nil
}
