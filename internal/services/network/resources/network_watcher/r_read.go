// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package network_watcher

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/networkwatchers"
	networkclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceNetworkWatcherRead(d *pluginsdk.ResourceData, meta any) error {
	client := networkclient.From(meta).NetworkWatchers
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id, err := networkwatchers.ParseNetworkWatcherID(d.Id())
	if err != nil {
		return err
	}

	resp, err := client.Get(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			d.SetId("")
			return pluginsdk.SetResourceIdentityData(d, id)
		}

		return fmt.Errorf("retrieving %s: %+v", *id, err)
	}

	return resourceNetworkWatcherFlatten(d, id, resp.Model)
}

func resourceNetworkWatcherFlatten(d *pluginsdk.ResourceData, id *networkwatchers.NetworkWatcherId, model *networkwatchers.NetworkWatcher) error {
	d.Set("name", id.NetworkWatcherName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model != nil {
		d.Set("location", location.NormalizeNilable(model.Location))

		if err := tags.FlattenAndSet(d, model.Tags); err != nil {
			return err
		}
	}

	return nil
}
