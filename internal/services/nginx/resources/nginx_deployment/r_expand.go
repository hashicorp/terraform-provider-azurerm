// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package nginx_deployment

import (
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-sdk/resource-manager/nginx/2025-11-01/nginxdeployments"
)

func expandNetworkProfile(public []FrontendPublic, private []FrontendPrivate, networkInterface []NetworkInterface) *nginxdeployments.NginxNetworkProfile {
	out := nginxdeployments.NginxNetworkProfile{
		FrontEndIPConfiguration:       &nginxdeployments.NginxFrontendIPConfiguration{},
		NetworkInterfaceConfiguration: &nginxdeployments.NginxNetworkInterfaceConfiguration{},
	}

	if len(public) > 0 && len(public[0].IpAddress) > 0 {
		var publicIPs []nginxdeployments.NginxPublicIPAddress
		for _, ip := range public[0].IpAddress {
			publicIPs = append(publicIPs, nginxdeployments.NginxPublicIPAddress{
				Id: pointer.To(ip),
			})
		}
		out.FrontEndIPConfiguration.PublicIPAddresses = &publicIPs
	}

	if len(private) > 0 {
		var privateIPs []nginxdeployments.NginxPrivateIPAddress
		for _, ip := range private {
			privateIPs = append(privateIPs, nginxdeployments.NginxPrivateIPAddress{
				PrivateIPAddress:          pointer.To(ip.IpAddress),
				PrivateIPAllocationMethod: pointer.ToEnum[nginxdeployments.NginxPrivateIPAllocationMethod](ip.AllocationMethod),
				SubnetId:                  pointer.To(ip.SubnetId),
			})
		}
		out.FrontEndIPConfiguration.PrivateIPAddresses = &privateIPs
	}

	if len(networkInterface) > 0 {
		out.NetworkInterfaceConfiguration.SubnetId = pointer.To(networkInterface[0].SubnetId)
	}

	return &out
}

func expandCreateForNginxDeployment(model DeploymentModel) (nginxdeployments.NginxDeployment, error) {
	req := nginxdeployments.NginxDeployment{}
	req.Name = pointer.To(model.Name)
	req.Location = model.Location
	req.Tags = pointer.To(model.Tags)

	if model.Sku != "" {
		req.Sku = pointer.To(nginxdeployments.ResourceSku{Name: model.Sku})
	}

	prop := &nginxdeployments.NginxDeploymentProperties{}

	prop.NetworkProfile = expandNetworkProfile(model.FrontendPublic, model.FrontendPrivate, model.NetworkInterface)

	isBasicSKU := strings.HasPrefix(model.Sku, "basic")
	hasScaling := model.Capacity > 0 || len(model.AutoScaleProfile) > 0
	if isBasicSKU && hasScaling {
		return req, errors.New("basic SKUs are incompatible with `capacity` or `auto_scale_profiles`")
	}
	if !isBasicSKU && !hasScaling {
		return req, fmt.Errorf("scaling is required for `sku` '%s', please provide `capacity` or `auto_scale_profiles`", model.Sku)
	}

	if model.Capacity > 0 {
		prop.ScalingProperties = &nginxdeployments.NginxDeploymentScalingProperties{
			Capacity: pointer.To(model.Capacity),
		}
	}

	if autoScaleProfile := model.AutoScaleProfile; len(autoScaleProfile) > 0 {
		var autoScaleProfiles []nginxdeployments.ScaleProfile
		for _, profile := range autoScaleProfile {
			autoScaleProfiles = append(autoScaleProfiles, nginxdeployments.ScaleProfile{
				Name: profile.Name,
				Capacity: nginxdeployments.ScaleProfileCapacity{
					Min: profile.Min,
					Max: profile.Max,
				},
			})
		}
		prop.ScalingProperties = &nginxdeployments.NginxDeploymentScalingProperties{
			AutoScaleSettings: &nginxdeployments.NginxDeploymentScalingPropertiesAutoScaleSettings{
				Profiles: autoScaleProfiles,
			},
		}
	}

	if model.Email != "" {
		prop.UserProfile = &nginxdeployments.NginxDeploymentUserProfile{
			PreferredEmail: pointer.To(model.Email),
		}
	}

	if model.UpgradeChannel != "" {
		prop.AutoUpgradeProfile = &nginxdeployments.AutoUpgradeProfile{
			UpgradeChannel: model.UpgradeChannel,
		}
	}

	if len(model.WebApplicationFirewall) > 0 {
		activationState := nginxdeployments.ActivationStateDisabled
		if model.WebApplicationFirewall[0].ActivationStateEnabled {
			activationState = nginxdeployments.ActivationStateEnabled
		}

		prop.NginxAppProtect = &nginxdeployments.NginxDeploymentPropertiesNginxAppProtect{
			WebApplicationFirewallSettings: nginxdeployments.WebApplicationFirewallSettings{
				ActivationState: &activationState,
			},
		}
	}

	req.Properties = prop

	expandedIdentity, err := identity.ExpandSystemAndUserAssignedMapFromModel(model.Identity)
	if err != nil {
		return req, fmt.Errorf("expanding identities: %+v", err)
	}

	req.Identity = expandedIdentity

	return req, nil
}
