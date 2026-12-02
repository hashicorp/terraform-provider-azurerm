// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package web_application_firewall_policy

import (
	"fmt"

	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2026-03-01/webapplicationfirewallpolicies"
	appgatewayclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/appgateway/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceWebApplicationFirewallPolicyDelete(d *pluginsdk.ResourceData, meta any) error {
	client := appgatewayclient.From(meta).WebApplicationFirewallPolicies
	ctx, cancel := timeouts.ForDelete(meta, d)
	defer cancel()

	id, err := webapplicationfirewallpolicies.ParseApplicationGatewayWebApplicationFirewallPolicyID(d.Id())
	if err != nil {
		return err
	}

	if err := client.DeleteThenPoll(ctx, *id); err != nil {
		return fmt.Errorf("deleting %s: %+v", *id, err)
	}

	return nil
}
