// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_cluster

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/networksecuritygroups"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/hcpopenshiftclusters"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (Resource) flatten(metadata sdk.ResourceMetaData, id hcpopenshiftclusters.HcpOpenShiftClusterId, model *hcpopenshiftclusters.HcpOpenShiftCluster) error {
	state := RedHatHcpOpenShiftClusterModel{
		Name:          id.HcpOpenShiftClusterName,
		ResourceGroup: id.ResourceGroupName,
	}

	if model != nil {
		state.Location = location.Normalize(model.Location)
		state.Tags = pointer.From(model.Tags)

		flattenedIdentity, err := identity.FlattenLegacySystemAndUserAssignedMapToModel(model.Identity)
		if err != nil {
			return fmt.Errorf("flattening `identity`: %+v", err)
		}
		state.Identity = flattenedIdentity

		if props := model.Properties; props != nil {
			state.Api = flattenHcpOpenShiftClusterApi(props.Api)
			state.Autoscaling = flattenHcpOpenShiftClusterAutoscaling(props.Autoscaling)
			state.ClusterImageRegistry = flattenHcpOpenShiftClusterImageRegistry(props.ClusterImageRegistry)
			if v := pointer.FromEnum(props.CryptoRestrictions); v != string(hcpopenshiftclusters.CryptoRestrictionsNone) {
				state.CryptoRestrictions = v
			}
			state.Dns = flattenHcpOpenShiftClusterDns(props.Dns)
			state.Etcd = flattenHcpOpenShiftClusterEtcd(props.Etcd)
			state.ImageDigestMirrors = flattenHcpOpenShiftClusterImageDigestMirrors(props.ImageDigestMirrors)
			state.Ingress = flattenHcpOpenShiftClusterIngress(props.Ingress)
			state.Network = flattenHcpOpenShiftClusterNetwork(props.Network)
			state.NodeDrainTimeoutInMinutes = pointer.From(props.NodeDrainTimeoutMinutes)
			platform, err := flattenHcpOpenShiftClusterPlatform(&props.Platform)
			if err != nil {
				return fmt.Errorf("flattening `platform`: %+v", err)
			}
			state.Platform = platform
			state.Version = flattenHcpOpenShiftClusterVersion(&props.Version)
			if props.Console != nil {
				state.ConsoleUrl = props.Console.Url
			}
		}
	}

	if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, &id); err != nil {
		return err
	}
	return metadata.Encode(&state)
}

func flattenHcpOpenShiftClusterApi(input *hcpopenshiftclusters.ApiProfile) []HcpOpenShiftClusterApiProfile {
	if input == nil {
		return []HcpOpenShiftClusterApiProfile{}
	}
	return []HcpOpenShiftClusterApiProfile{
		{
			Url:             input.Url,
			Visibility:      pointer.FromEnum(input.Visibility),
			AuthorizedCidrs: pointer.From(input.AuthorizedCidrs),
		},
	}
}

func flattenHcpOpenShiftClusterAutoscaling(input *hcpopenshiftclusters.ClusterAutoscalingProfile) []HcpOpenShiftClusterAutoscalingProfile {
	if input == nil {
		return []HcpOpenShiftClusterAutoscalingProfile{}
	}
	return []HcpOpenShiftClusterAutoscalingProfile{
		{
			MaxNodesTotal:               pointer.From(input.MaxNodesTotal),
			MaxPodGracePeriodSeconds:    pointer.From(input.MaxPodGracePeriodSeconds),
			MaxNodeProvisionTimeSeconds: pointer.From(input.MaxNodeProvisionTimeSeconds),
			PodPriorityThreshold:        pointer.From(input.PodPriorityThreshold),
		},
	}
}

func flattenHcpOpenShiftClusterDns(input *hcpopenshiftclusters.DnsProfile) []HcpOpenShiftClusterDnsProfile {
	if input == nil {
		return []HcpOpenShiftClusterDnsProfile{}
	}
	return []HcpOpenShiftClusterDnsProfile{
		{
			BaseDomain:       pointer.From(input.BaseDomain),
			BaseDomainPrefix: pointer.From(input.BaseDomainPrefix),
		},
	}
}

func flattenHcpOpenShiftClusterNetwork(input *hcpopenshiftclusters.NetworkProfile) []HcpOpenShiftClusterNetworkProfile {
	if input == nil {
		return []HcpOpenShiftClusterNetworkProfile{}
	}
	return []HcpOpenShiftClusterNetworkProfile{
		{
			NetworkType: pointer.FromEnum(input.NetworkType),
			PodCidr:     pointer.From(input.PodCidr),
			ServiceCidr: pointer.From(input.ServiceCidr),
			MachineCidr: pointer.From(input.MachineCidr),
			HostPrefix:  pointer.From(input.HostPrefix),
		},
	}
}

func flattenHcpOpenShiftClusterIngress(input *hcpopenshiftclusters.IngressProfile) []HcpOpenShiftClusterIngressProfile {
	if input == nil {
		return []HcpOpenShiftClusterIngressProfile{}
	}
	return []HcpOpenShiftClusterIngressProfile{
		{
			Type: pointer.FromEnum(input.Type),
		},
	}
}

func flattenHcpOpenShiftClusterPlatform(input *hcpopenshiftclusters.PlatformProfile) ([]HcpOpenShiftClusterPlatformProfile, error) {
	if input == nil {
		return []HcpOpenShiftClusterPlatformProfile{}, nil
	}

	subnetId, err := commonids.ParseSubnetIDInsensitively(input.SubnetId)
	if err != nil {
		return nil, err
	}

	vnetIntegrationSubnetId, err := commonids.ParseSubnetIDInsensitively(input.VnetIntegrationSubnetId)
	if err != nil {
		return nil, err
	}

	networkSecurityGroupId, err := networksecuritygroups.ParseNetworkSecurityGroupIDInsensitively(input.NetworkSecurityGroupId)
	if err != nil {
		return nil, err
	}

	operatorsAuthentication, err := flattenHcpOpenShiftClusterOperatorsAuthentication(&input.OperatorsAuthentication)
	if err != nil {
		return nil, fmt.Errorf("flattening `operators_authentication`: %+v", err)
	}

	containerRegistry, err := flattenHcpOpenShiftClusterContainerRegistry(input.ContainerRegistry)
	if err != nil {
		return nil, fmt.Errorf("flattening `container_registry`: %+v", err)
	}

	return []HcpOpenShiftClusterPlatformProfile{
		{
			ContainerRegistry:        containerRegistry,
			ManagedResourceGroupName: pointer.From(input.ManagedResourceGroup),
			SubnetId:                 subnetId.ID(),
			VnetIntegrationSubnetId:  vnetIntegrationSubnetId.ID(),
			OutboundType:             pointer.FromEnum(input.OutboundType),
			NetworkSecurityGroupId:   networkSecurityGroupId.ID(),
			OperatorsAuthentication:  operatorsAuthentication,
			IssuerUrl:                input.IssuerURL,
		},
	}, nil
}

func flattenHcpOpenShiftClusterContainerRegistry(input *hcpopenshiftclusters.ContainerRegistryProfile) ([]HcpOpenShiftClusterContainerRegistryProfile, error) {
	if input == nil || input.ManagedIdentity == nil {
		return []HcpOpenShiftClusterContainerRegistryProfile{}, nil
	}

	id, err := commonids.ParseUserAssignedIdentityIDInsensitively(*input.ManagedIdentity)
	if err != nil {
		return nil, err
	}
	return []HcpOpenShiftClusterContainerRegistryProfile{
		{
			UserAssignedIdentityId: id.ID(),
		},
	}, nil
}

func flattenHcpOpenShiftClusterOperatorsAuthentication(input *hcpopenshiftclusters.OperatorsAuthenticationProfile) ([]HcpOpenShiftClusterOperatorsAuthentication, error) {
	if input == nil {
		return []HcpOpenShiftClusterOperatorsAuthentication{}, nil
	}

	controlPlaneOperators, err := flattenHcpOpenShiftClusterUserAssignedIdentityMap(input.UserAssignedIdentities.ControlPlaneOperators)
	if err != nil {
		return nil, fmt.Errorf("parsing `control_plane_operators`: %+v", err)
	}

	dataPlaneOperators, err := flattenHcpOpenShiftClusterUserAssignedIdentityMap(input.UserAssignedIdentities.DataPlaneOperators)
	if err != nil {
		return nil, fmt.Errorf("parsing `data_plane_operators`: %+v", err)
	}

	serviceUserAssignedIdentityId, err := commonids.ParseUserAssignedIdentityIDInsensitively(input.UserAssignedIdentities.ServiceManagedIdentity)
	if err != nil {
		return nil, err
	}

	return []HcpOpenShiftClusterOperatorsAuthentication{
		{
			UserAssignedIdentities: []HcpOpenShiftClusterUserAssignedIdentities{
				{
					ControlPlaneOperators:         controlPlaneOperators,
					DataPlaneOperators:            dataPlaneOperators,
					ServiceUserAssignedIdentityId: serviceUserAssignedIdentityId.ID(),
				},
			},
		},
	}, nil
}

func flattenHcpOpenShiftClusterUserAssignedIdentityMap(input map[string]string) (map[string]string, error) {
	if input == nil {
		return map[string]string{}, nil
	}

	result := make(map[string]string, 0)
	for name, raw := range input {
		id, err := commonids.ParseUserAssignedIdentityIDInsensitively(raw)
		if err != nil {
			return nil, err
		}
		result[name] = id.ID()
	}
	return result, nil
}

func flattenHcpOpenShiftClusterImageRegistry(input *hcpopenshiftclusters.ClusterImageRegistryProfile) []HcpOpenShiftClusterImageRegistryProfile {
	if input == nil {
		return []HcpOpenShiftClusterImageRegistryProfile{}
	}
	return []HcpOpenShiftClusterImageRegistryProfile{
		{
			State: pointer.FromEnum(input.State),
		},
	}
}

func flattenHcpOpenShiftClusterVersion(input *hcpopenshiftclusters.VersionProfile) []HcpOpenShiftClusterVersionProfile {
	if input == nil {
		return []HcpOpenShiftClusterVersionProfile{}
	}
	return []HcpOpenShiftClusterVersionProfile{
		{
			Id:           input.Id,
			ChannelGroup: pointer.From(input.ChannelGroup),
		},
	}
}

func flattenHcpOpenShiftClusterImageDigestMirrors(input *[]hcpopenshiftclusters.ImageDigestMirror) []HcpOpenShiftClusterImageDigestMirror {
	if input == nil {
		return []HcpOpenShiftClusterImageDigestMirror{}
	}
	result := make([]HcpOpenShiftClusterImageDigestMirror, 0, len(*input))
	for _, item := range *input {
		result = append(result, HcpOpenShiftClusterImageDigestMirror{
			Source:  item.Source,
			Mirrors: item.Mirrors,
		})
	}
	return result
}

func flattenHcpOpenShiftClusterEtcd(input *hcpopenshiftclusters.EtcdProfile) []HcpOpenShiftClusterEtcdProfile {
	if input == nil || input.DataEncryption == nil {
		return []HcpOpenShiftClusterEtcdProfile{}
	}
	dataEncryption := HcpOpenShiftClusterEtcdDataEncryptionProfile{
		KeyManagementMode: string(input.DataEncryption.KeyManagementMode),
	}
	if input.DataEncryption.CustomerManaged != nil {
		customerManaged := input.DataEncryption.CustomerManaged
		flattenedCustomerManaged := HcpOpenShiftClusterCustomerManagedEncryption{
			EncryptionType: pointer.FromEnum(customerManaged.EncryptionType),
		}
		if customerManaged.Kms != nil {
			flattenedCustomerManaged.KeyManagementService = []HcpOpenShiftClusterKmsEncryption{
				{
					VaultName:    customerManaged.Kms.VaultName,
					KeyVaultType: pointer.FromEnum(customerManaged.Kms.KeyVaultType),
					Visibility:   string(customerManaged.Kms.Visibility),
					ActiveKey: []HcpOpenShiftClusterKmsKey{
						{
							Name:    customerManaged.Kms.ActiveKey.Name,
							Version: customerManaged.Kms.ActiveKey.Version,
						},
					},
				},
			}
		}
		dataEncryption.CustomerManaged = []HcpOpenShiftClusterCustomerManagedEncryption{flattenedCustomerManaged}
	}
	return []HcpOpenShiftClusterEtcdProfile{
		{
			DataEncryption: []HcpOpenShiftClusterEtcdDataEncryptionProfile{dataEncryption},
		},
	}
}
