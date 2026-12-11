// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package subnet_route_table_association

import (
	"fmt"
	"log"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/subnets"
	networkclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceSubnetRouteTableAssociationRead(d *pluginsdk.ResourceData, meta any) error {
	client := networkclient.From(meta).Subnets
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id, err := commonids.ParseSubnetID(d.Id())
	if err != nil {
		return err
	}

	resp, err := client.Get(ctx, *id, subnets.DefaultGetOperationOptions())
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			log.Printf("[DEBUG] %s could not be found - removing from state!", id)
			d.SetId("")
			return nil
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	return resourceSubnetRouteTableAssociationFlatten(d, id, resp.Model)
}

func resourceSubnetRouteTableAssociationFlatten(d *pluginsdk.ResourceData, id *commonids.SubnetId, model *subnets.Subnet) error {
	if model == nil {
		return fmt.Errorf("retrieving %s: `model` was nil", id)
	}

	props := model.Properties
	if props == nil {
		return fmt.Errorf("retrieving %s: `properties` was nil", id)
	}

	routeTable := props.RouteTable
	if routeTable == nil {
		log.Printf("[DEBUG] %s doesn't have a Route Table - removing from state!", id)
		d.SetId("")
		return nil
	}

	d.Set("subnet_id", model.Id)
	d.Set("route_table_id", routeTable.Id)

	return pluginsdk.SetResourceIdentityData(d, id)
}
