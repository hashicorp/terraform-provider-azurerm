// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_cluster

import (
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/hcpopenshiftclusters"
)

func expandHcpOpenShiftClusterApi(input []HcpOpenShiftClusterApiProfile) *hcpopenshiftclusters.ApiProfile {
	if len(input) == 0 {
		return nil
	}

	result := &hcpopenshiftclusters.ApiProfile{
		Visibility: pointer.ToEnum[hcpopenshiftclusters.Visibility](input[0].Visibility),
	}

	if len(input[0].AuthorizedCidrs) > 0 {
		result.AuthorizedCidrs = pointer.To(input[0].AuthorizedCidrs)
	}

	return result
}

func expandHcpOpenShiftClusterAutoscaling(input []HcpOpenShiftClusterAutoscalingProfile) *hcpopenshiftclusters.ClusterAutoscalingProfile {
	if len(input) == 0 {
		return nil
	}

	return &hcpopenshiftclusters.ClusterAutoscalingProfile{
		MaxNodesTotal:               pointer.To(input[0].MaxNodesTotal),
		MaxPodGracePeriodSeconds:    pointer.To(input[0].MaxPodGracePeriodSeconds),
		MaxNodeProvisionTimeSeconds: pointer.To(input[0].MaxNodeProvisionTimeSeconds),
		PodPriorityThreshold:        pointer.To(input[0].PodPriorityThreshold),
	}
}

func expandHcpOpenShiftClusterDns(input []HcpOpenShiftClusterDnsProfile) *hcpopenshiftclusters.DnsProfile {
	if len(input) == 0 {
		return nil
	}

	return &hcpopenshiftclusters.DnsProfile{
		BaseDomainPrefix: pointer.To(input[0].BaseDomainPrefix),
	}
}

func expandHcpOpenShiftClusterNetwork(input []HcpOpenShiftClusterNetworkProfile) *hcpopenshiftclusters.NetworkProfile {
	if len(input) == 0 {
		return nil
	}

	return &hcpopenshiftclusters.NetworkProfile{
		NetworkType: pointer.ToEnum[hcpopenshiftclusters.NetworkType](input[0].NetworkType),
		PodCidr:     pointer.To(input[0].PodCidr),
		ServiceCidr: pointer.To(input[0].ServiceCidr),
		MachineCidr: pointer.To(input[0].MachineCidr),
		HostPrefix:  pointer.To(input[0].HostPrefix),
	}
}

func expandHcpOpenShiftClusterIngress(input []HcpOpenShiftClusterIngressProfile) *hcpopenshiftclusters.IngressProfile {
	if len(input) == 0 {
		return nil
	}

	return &hcpopenshiftclusters.IngressProfile{
		Type: pointer.ToEnum[hcpopenshiftclusters.IngressType](input[0].Type),
	}
}

func expandHcpOpenShiftClusterPlatform(input []HcpOpenShiftClusterPlatformProfile) hcpopenshiftclusters.PlatformProfile {
	if len(input) == 0 {
		return hcpopenshiftclusters.PlatformProfile{}
	}

	result := hcpopenshiftclusters.PlatformProfile{
		ContainerRegistry:       expandHcpOpenShiftClusterContainerRegistry(input[0].ContainerRegistry),
		SubnetId:                input[0].SubnetId,
		VnetIntegrationSubnetId: input[0].VnetIntegrationSubnetId,
		OutboundType:            pointer.ToEnum[hcpopenshiftclusters.OutboundType](input[0].OutboundType),
		NetworkSecurityGroupId:  input[0].NetworkSecurityGroupId,
		OperatorsAuthentication: expandHcpOpenShiftClusterOperatorsAuthentication(input[0].OperatorsAuthentication),
	}

	if input[0].ManagedResourceGroupName != "" {
		result.ManagedResourceGroup = pointer.To(input[0].ManagedResourceGroupName)
	}

	return result
}

func expandHcpOpenShiftClusterContainerRegistry(input []HcpOpenShiftClusterContainerRegistryProfile) *hcpopenshiftclusters.ContainerRegistryProfile {
	if len(input) == 0 {
		return nil
	}

	return &hcpopenshiftclusters.ContainerRegistryProfile{
		ManagedIdentity: pointer.To(input[0].UserAssignedIdentityId),
	}
}

func expandHcpOpenShiftClusterOperatorsAuthentication(input []HcpOpenShiftClusterOperatorsAuthentication) hcpopenshiftclusters.OperatorsAuthenticationProfile {
	result := hcpopenshiftclusters.OperatorsAuthenticationProfile{}

	if len(input) == 0 || len(input[0].UserAssignedIdentities) == 0 {
		return result
	}

	identities := input[0].UserAssignedIdentities[0]
	result.UserAssignedIdentities = hcpopenshiftclusters.UserAssignedIdentitiesProfile{
		ControlPlaneOperators:  identities.ControlPlaneOperators,
		DataPlaneOperators:     identities.DataPlaneOperators,
		ServiceManagedIdentity: identities.ServiceUserAssignedIdentityId,
	}

	return result
}

func expandHcpOpenShiftClusterImageRegistry(input []HcpOpenShiftClusterImageRegistryProfile) *hcpopenshiftclusters.ClusterImageRegistryProfile {
	if len(input) == 0 {
		return nil
	}

	return &hcpopenshiftclusters.ClusterImageRegistryProfile{
		State: pointer.ToEnum[hcpopenshiftclusters.ClusterImageRegistryState](input[0].State),
	}
}

func expandHcpOpenShiftClusterVersion(input []HcpOpenShiftClusterVersionProfile) hcpopenshiftclusters.VersionProfile {
	if len(input) == 0 {
		return hcpopenshiftclusters.VersionProfile{}
	}

	return hcpopenshiftclusters.VersionProfile{
		Id:           input[0].Id,
		ChannelGroup: pointer.To(input[0].ChannelGroup),
	}
}

func expandHcpOpenShiftClusterImageDigestMirrors(input []HcpOpenShiftClusterImageDigestMirror) *[]hcpopenshiftclusters.ImageDigestMirror {
	result := make([]hcpopenshiftclusters.ImageDigestMirror, 0, len(input))

	for _, item := range input {
		result = append(result, hcpopenshiftclusters.ImageDigestMirror{
			Source:  item.Source,
			Mirrors: item.Mirrors,
		})
	}

	return &result
}

func expandHcpOpenShiftClusterEtcd(input []HcpOpenShiftClusterEtcdProfile) *hcpopenshiftclusters.EtcdProfile {
	if len(input) == 0 || len(input[0].DataEncryption) == 0 {
		return nil
	}

	dataEncryption := input[0].DataEncryption[0]
	result := &hcpopenshiftclusters.EtcdProfile{
		DataEncryption: &hcpopenshiftclusters.EtcdDataEncryptionProfile{
			KeyManagementMode: hcpopenshiftclusters.EtcdDataEncryptionKeyManagementModeType(dataEncryption.KeyManagementMode),
		},
	}

	if len(dataEncryption.CustomerManaged) > 0 {
		customerManaged := dataEncryption.CustomerManaged[0]
		result.DataEncryption.CustomerManaged = &hcpopenshiftclusters.CustomerManagedEncryptionProfile{
			EncryptionType: pointer.ToEnum[hcpopenshiftclusters.CustomerManagedEncryptionType](customerManaged.EncryptionType),
		}

		if len(customerManaged.KeyManagementService) > 0 {
			kms := customerManaged.KeyManagementService[0]
			result.DataEncryption.CustomerManaged.Kms = &hcpopenshiftclusters.KmsEncryptionProfile{
				VaultName:  kms.VaultName,
				Visibility: hcpopenshiftclusters.KeyVaultVisibility(kms.Visibility),
			}

			if kms.KeyVaultType != "" {
				result.DataEncryption.CustomerManaged.Kms.KeyVaultType = pointer.ToEnum[hcpopenshiftclusters.KmsKeyVaultType](kms.KeyVaultType)
			}

			if len(kms.ActiveKey) > 0 {
				result.DataEncryption.CustomerManaged.Kms.ActiveKey = hcpopenshiftclusters.KmsKey{
					Name:    kms.ActiveKey[0].Name,
					Version: kms.ActiveKey[0].Version,
				}
			}
		}
	}

	return result
}
