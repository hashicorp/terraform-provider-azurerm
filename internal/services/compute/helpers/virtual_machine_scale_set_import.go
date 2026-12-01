// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"context"
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2025-04-01/virtualmachinescalesets"
	computeclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/compute/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func ImportOrchestratedVirtualMachineScaleSet(ctx context.Context, d *pluginsdk.ResourceData, meta any) (data []*pluginsdk.ResourceData, err error) {
	id, err := virtualmachinescalesets.ParseVirtualMachineScaleSetID(d.Id())
	if err != nil {
		return []*pluginsdk.ResourceData{}, err
	}

	client := computeclient.From(meta).VirtualMachineScaleSetsClient
	options := virtualmachinescalesets.DefaultGetOperationOptions()
	options.Expand = pointer.To(virtualmachinescalesets.ExpandTypesForGetVMScaleSetsUserData)
	if _, err = client.Get(ctx, *id, options); err != nil {
		return []*pluginsdk.ResourceData{}, fmt.Errorf("retrieving %s: %+v", id, err)
	}

	return []*pluginsdk.ResourceData{d}, nil
}

func ImportVirtualMachineScaleSet(osType virtualmachinescalesets.OperatingSystemTypes, resourceType string) pluginsdk.ImporterFunc {
	return func(ctx context.Context, d *pluginsdk.ResourceData, meta any) (data []*pluginsdk.ResourceData, err error) {
		id, err := virtualmachinescalesets.ParseVirtualMachineScaleSetID(d.Id())
		if err != nil {
			return []*pluginsdk.ResourceData{}, err
		}

		client := computeclient.From(meta).VirtualMachineScaleSetsClient
		options := virtualmachinescalesets.DefaultGetOperationOptions()
		options.Expand = pointer.To(virtualmachinescalesets.ExpandTypesForGetVMScaleSetsUserData)
		vm, err := client.Get(ctx, *id, options)
		if err != nil {
			return []*pluginsdk.ResourceData{}, fmt.Errorf("retrieving %s: %+v", id, err)
		}

		if vm.Model == nil {
			return []*pluginsdk.ResourceData{}, fmt.Errorf("retrieving %s: `model` was nil", id)
		}

		if vm.Model.Properties == nil {
			return []*pluginsdk.ResourceData{}, fmt.Errorf("retrieving %s: `properties` was nil", id)
		}

		if vm.Model.Properties.VirtualMachineProfile == nil {
			return []*pluginsdk.ResourceData{}, fmt.Errorf("retrieving %s: `properties.virtualMachineProfile` was nil", id)
		}

		if vm.Model.Properties.VirtualMachineProfile.OsProfile == nil {
			return []*pluginsdk.ResourceData{}, fmt.Errorf("retrieving %s: `properties.virtualMachineProfile.osProfile` was nil", id)
		}

		isCorrectOS := false
		hasSshKeys := false
		if profile := vm.Model.Properties.VirtualMachineProfile.OsProfile; profile != nil {
			if profile.LinuxConfiguration != nil && osType == virtualmachinescalesets.OperatingSystemTypesLinux {
				isCorrectOS = true

				if profile.LinuxConfiguration.Ssh != nil && profile.LinuxConfiguration.Ssh.PublicKeys != nil {
					hasSshKeys = len(*profile.LinuxConfiguration.Ssh.PublicKeys) > 0
				}
			}

			if profile.WindowsConfiguration != nil && osType == virtualmachinescalesets.OperatingSystemTypesWindows {
				isCorrectOS = true
			}
		}

		if !isCorrectOS {
			return []*pluginsdk.ResourceData{}, fmt.Errorf("the `%s` resource only supports %s Virtual Machine Scale Sets", resourceType, string(osType))
		}

		if !hasSshKeys {
			d.Set("admin_password", "ignored-as-imported")
		}

		var updatedExtensions []map[string]any
		if vm.Model.Properties.VirtualMachineProfile.ExtensionProfile != nil {
			if extensionsProfile := vm.Model.Properties.VirtualMachineProfile.ExtensionProfile; extensionsProfile != nil {
				for _, v := range *extensionsProfile.Extensions {
					if v.Properties != nil {
						v.Properties.ProtectedSettings = nil
					}
				}
				updatedExtensions, err = FlattenVirtualMachineScaleSetExtensions(extensionsProfile, d)
				if err != nil {
					return []*pluginsdk.ResourceData{}, fmt.Errorf("could not read VMSS extensions data for %s", id)
				}
			}
		}
		d.Set("extension", updatedExtensions)

		return []*pluginsdk.ResourceData{d}, nil
	}
}
