// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package lb_rule

import (
	"fmt"
	"log"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/loadbalancers"
	loadbalancerclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/loadbalancer/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceArmLoadBalancerRuleRead(d *pluginsdk.ResourceData, meta any) error {
	client := loadbalancerclient.From(meta).LoadBalancersClient
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id, err := loadbalancers.ParseLoadBalancingRuleID(d.Id())
	if err != nil {
		return err
	}

	plbId := loadbalancers.ProviderLoadBalancerId{SubscriptionId: id.SubscriptionId, ResourceGroupName: id.ResourceGroupName, LoadBalancerName: id.LoadBalancerName}
	loadBalancer, err := client.Get(ctx, plbId, loadbalancers.GetOperationOptions{})
	if err != nil {
		if response.WasNotFound(loadBalancer.HttpResponse) {
			d.SetId("")
			log.Printf("[INFO] Load Balancer %q not found. Removing from state", id.LoadBalancerName)
			return nil
		}
		return fmt.Errorf("retrieving %s: %+v", plbId, err)
	}

	var config *loadbalancers.LoadBalancingRule
	if model := loadBalancer.Model; model != nil {
		var exists bool
		config, _, exists = FindLoadBalancerRuleByName(model, id.LoadBalancingRuleName)
		if !exists {
			d.SetId("")
			log.Printf("[INFO] Load Balancer Rule %q not found. Removing from state", id.LoadBalancingRuleName)
			return nil
		}
	}

	return resourceArmLoadBalancerRuleFlatten(d, id, config)
}
