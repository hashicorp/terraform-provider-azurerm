// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package public_ip

import (
	"fmt"

	"context"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/networkinterfaces"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/publicipaddresses"
	"github.com/hashicorp/terraform-provider-azurerm/internal/locks"
	networkclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
	"strings"
)

func resourcePublicIpDelete(d *pluginsdk.ResourceData, meta any) error {
	networkClient := networkclient.From(meta)
	client := networkClient.PublicIPAddresses
	ctx, cancel := timeouts.ForDelete(meta, d)
	defer cancel()

	id, err := commonids.ParsePublicIPAddressID(d.Id())
	if err != nil {
		return err
	}

	existing, err := client.Get(ctx, *id, publicipaddresses.DefaultGetOperationOptions())
	if err != nil {
		if response.WasNotFound(existing.HttpResponse) {
			return nil
		}
		return fmt.Errorf("retrieving %s before deleting: %+v", *id, err)
	}

	if existing.Model == nil {
		return fmt.Errorf("retrieving %s before deleting: `model` was nil", *id)
	}

	if properties := existing.Model.Properties; properties != nil && properties.IPConfiguration != nil && properties.IPConfiguration.Id != nil {
		ipConfigurationId, err := commonids.ParseNetworkInterfaceIPConfigurationIDInsensitively(*properties.IPConfiguration.Id)
		if err != nil {
			if strings.Contains(strings.ToLower(*properties.IPConfiguration.Id), "/networkinterfaces/") {
				return fmt.Errorf("parsing network interface IP configuration ID %q: %+v", *properties.IPConfiguration.Id, err)
			}
		} else {
			if err := detachPublicIpFromNetworkInterface(ctx, networkClient.NetworkInterfaces, *id, ipConfigurationId); err != nil {
				return fmt.Errorf("detaching %s from network interface before deleting: %+v", *id, err)
			}
		}
	}

	if err := client.DeleteThenPoll(ctx, *id); err != nil {
		return fmt.Errorf("deleting %s: %+v", *id, err)
	}

	return nil
}

// Terraform may destroy a referenced Public IP before applying the NIC's in-place update to remove it.
func detachPublicIpFromNetworkInterface(ctx context.Context, client *networkinterfaces.NetworkInterfacesClient, publicIpId commonids.PublicIPAddressId, ipConfigurationId *commonids.NetworkInterfaceIPConfigurationId) error {
	networkInterfaceId := commonids.NewNetworkInterfaceID(
		ipConfigurationId.SubscriptionId,
		ipConfigurationId.ResourceGroupName,
		ipConfigurationId.NetworkInterfaceName,
	)

	locks.ByID(strings.ToLower(networkInterfaceId.ID()))
	defer locks.UnlockByID(strings.ToLower(networkInterfaceId.ID()))

	existing, err := client.Get(ctx, networkInterfaceId, networkinterfaces.DefaultGetOperationOptions())
	if err != nil {
		if response.WasNotFound(existing.HttpResponse) {
			return nil
		}
		return fmt.Errorf("retrieving %s: %+v", networkInterfaceId, err)
	}

	if existing.Model == nil {
		return fmt.Errorf("retrieving %s: `model` was nil", networkInterfaceId)
	}
	if existing.Model.Properties == nil {
		return fmt.Errorf("retrieving %s: `properties` was nil", networkInterfaceId)
	}
	if existing.Model.Properties.IPConfigurations == nil {
		return nil
	}

	for i, ipConfiguration := range *existing.Model.Properties.IPConfigurations {
		if ipConfiguration.Properties == nil || ipConfiguration.Properties.PublicIPAddress == nil || ipConfiguration.Properties.PublicIPAddress.Id == nil {
			continue
		}

		if !strings.EqualFold(*ipConfiguration.Properties.PublicIPAddress.Id, publicIpId.ID()) {
			continue
		}

		if ipConfiguration.Id != nil && !strings.EqualFold(*ipConfiguration.Id, ipConfigurationId.ID()) {
			continue
		}
		if ipConfiguration.Id == nil && (ipConfiguration.Name == nil || !strings.EqualFold(*ipConfiguration.Name, ipConfigurationId.IpConfigurationName)) {
			continue
		}

		(*existing.Model.Properties.IPConfigurations)[i].Properties.PublicIPAddress = nil
		if err := client.CreateOrUpdateThenPoll(ctx, networkInterfaceId, *existing.Model); err != nil {
			return fmt.Errorf("updating %s to detach Public IP address %s: %+v", networkInterfaceId, publicIpId, err)
		}
		return nil
	}

	return nil
}
