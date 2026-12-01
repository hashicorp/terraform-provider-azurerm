// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"context"
	"fmt"

	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2024-03-01/virtualmachines"
	computeclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/compute/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func ImportVirtualMachine(osType virtualmachines.OperatingSystemTypes, resourceType string) pluginsdk.ImporterFunc {
	return func(ctx context.Context, d *pluginsdk.ResourceData, meta any) (data []*pluginsdk.ResourceData, err error) {
		id, err := virtualmachines.ParseVirtualMachineID(d.Id())
		if err != nil {
			return []*pluginsdk.ResourceData{}, err
		}

		client := computeclient.From(meta).VirtualMachinesClient
		vm, err := client.Get(ctx, *id, virtualmachines.DefaultGetOperationOptions())
		if err != nil {
			return []*pluginsdk.ResourceData{}, fmt.Errorf("retrieving %s: %+v", id, err)
		}

		if model := vm.Model; model == nil || model.Properties == nil {
			return []*pluginsdk.ResourceData{}, fmt.Errorf("retrieving %s: `properties` was nil", id)
		}

		isCorrectOS := false
		if profile := vm.Model.Properties.StorageProfile; profile != nil {
			if profile.OsDisk != nil && profile.OsDisk.OsType != nil && *profile.OsDisk.OsType == osType {
				isCorrectOS = true
			}

			if profile.OsDisk.Vhd != nil {
				return []*pluginsdk.ResourceData{}, fmt.Errorf("the `%s` resource only supports Managed Disks - please use the `azurerm_virtual_machine` resource for Unmanaged Disks", resourceType)
			}
		}

		if !isCorrectOS {
			return []*pluginsdk.ResourceData{}, fmt.Errorf("the `%s` resource only supports %s Virtual Machines", resourceType, string(osType))
		}

		if vm.Model.Properties.OsProfile != nil { // machines importing existing managed disks do not have an OSProfile
			hasSshKeys := false
			if osType == virtualmachines.OperatingSystemTypesLinux {
				if linux := vm.Model.Properties.OsProfile.LinuxConfiguration; linux != nil {
					if linux.Ssh != nil && linux.Ssh.PublicKeys != nil {
						hasSshKeys = len(*linux.Ssh.PublicKeys) > 0
					}
				}
			}

			if !hasSshKeys {
				d.Set("admin_password", "ignored-as-imported")
			}
		}

		return []*pluginsdk.ResourceData{d}, nil
	}
}
