// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_cluster

import "github.com/hashicorp/go-azure-helpers/resourcemanager/identity"

func (r Resource) ModelObject() any {
	return &RedHatHcpOpenShiftClusterModel{}
}

type RedHatHcpOpenShiftClusterModel struct {
	Name                      string                                     `tfschema:"name"`
	ResourceGroup             string                                     `tfschema:"resource_group_name"`
	Location                  string                                     `tfschema:"location"`
	Tags                      map[string]string                          `tfschema:"tags"`
	Identity                  []identity.ModelSystemAssignedUserAssigned `tfschema:"identity"`
	Version                   []HcpOpenShiftClusterVersionProfile        `tfschema:"version"`
	Dns                       []HcpOpenShiftClusterDnsProfile            `tfschema:"dns"`
	Network                   []HcpOpenShiftClusterNetworkProfile        `tfschema:"network"`
	ConsoleUrl                string                                     `tfschema:"console_url"`
	Api                       []HcpOpenShiftClusterApiProfile            `tfschema:"api"`
	Ingress                   []HcpOpenShiftClusterIngressProfile        `tfschema:"ingress"`
	Platform                  []HcpOpenShiftClusterPlatformProfile       `tfschema:"platform"`
	Autoscaling               []HcpOpenShiftClusterAutoscalingProfile    `tfschema:"autoscaling"`
	Etcd                      []HcpOpenShiftClusterEtcdProfile           `tfschema:"etcd"`
	ImageDigestMirrors        []HcpOpenShiftClusterImageDigestMirror     `tfschema:"image_digest_mirror"`
	NodeDrainTimeoutInMinutes int64                                      `tfschema:"node_drain_timeout_in_minutes"`
	ClusterImageRegistry      []HcpOpenShiftClusterImageRegistryProfile  `tfschema:"cluster_image_registry"`
	CryptoRestrictions        string                                     `tfschema:"crypto_restrictions"`
}

type HcpOpenShiftClusterVersionProfile struct {
	Id           string `tfschema:"id"`
	ChannelGroup string `tfschema:"channel_group"`
}

type HcpOpenShiftClusterDnsProfile struct {
	BaseDomain       string `tfschema:"base_domain"`
	BaseDomainPrefix string `tfschema:"base_domain_prefix"`
}

type HcpOpenShiftClusterNetworkProfile struct {
	NetworkType string `tfschema:"network_type"`
	PodCidr     string `tfschema:"pod_cidr"`
	ServiceCidr string `tfschema:"service_cidr"`
	MachineCidr string `tfschema:"machine_cidr"`
	HostPrefix  int64  `tfschema:"host_prefix"`
}

type HcpOpenShiftClusterApiProfile struct {
	Url             string   `tfschema:"url"`
	Visibility      string   `tfschema:"visibility"`
	AuthorizedCidrs []string `tfschema:"authorized_cidrs"`
}

type HcpOpenShiftClusterIngressProfile struct {
	Type string `tfschema:"type"`
}

type HcpOpenShiftClusterPlatformProfile struct {
	ContainerRegistry        []HcpOpenShiftClusterContainerRegistryProfile `tfschema:"container_registry"`
	ManagedResourceGroupName string                                        `tfschema:"managed_resource_group_name"`
	SubnetId                 string                                        `tfschema:"subnet_id"`
	VnetIntegrationSubnetId  string                                        `tfschema:"vnet_integration_subnet_id"`
	OutboundType             string                                        `tfschema:"outbound_type"`
	NetworkSecurityGroupId   string                                        `tfschema:"network_security_group_id"`
	OperatorsAuthentication  []HcpOpenShiftClusterOperatorsAuthentication  `tfschema:"operators_authentication"`
	IssuerUrl                string                                        `tfschema:"issuer_url"`
}

type HcpOpenShiftClusterContainerRegistryProfile struct {
	UserAssignedIdentityId string `tfschema:"user_assigned_identity_id"`
}

type HcpOpenShiftClusterOperatorsAuthentication struct {
	UserAssignedIdentities []HcpOpenShiftClusterUserAssignedIdentities `tfschema:"user_assigned_identities"`
}

type HcpOpenShiftClusterUserAssignedIdentities struct {
	ControlPlaneOperators         map[string]string `tfschema:"control_plane_operators"`
	DataPlaneOperators            map[string]string `tfschema:"data_plane_operators"`
	ServiceUserAssignedIdentityId string            `tfschema:"service_user_assigned_identity_id"`
}

type HcpOpenShiftClusterAutoscalingProfile struct {
	MaxNodesTotal               int64 `tfschema:"max_nodes_total"`
	MaxPodGracePeriodSeconds    int64 `tfschema:"max_pod_grace_period_seconds"`
	MaxNodeProvisionTimeSeconds int64 `tfschema:"max_node_provision_time_seconds"`
	PodPriorityThreshold        int64 `tfschema:"pod_priority_threshold"`
}

type HcpOpenShiftClusterEtcdProfile struct {
	DataEncryption []HcpOpenShiftClusterEtcdDataEncryptionProfile `tfschema:"data_encryption"`
}

type HcpOpenShiftClusterEtcdDataEncryptionProfile struct {
	KeyManagementMode string                                         `tfschema:"key_management_mode"`
	CustomerManaged   []HcpOpenShiftClusterCustomerManagedEncryption `tfschema:"customer_managed"`
}

type HcpOpenShiftClusterCustomerManagedEncryption struct {
	EncryptionType       string                             `tfschema:"encryption_type"`
	KeyManagementService []HcpOpenShiftClusterKmsEncryption `tfschema:"key_management_service"`
}

type HcpOpenShiftClusterKmsEncryption struct {
	VaultName    string                      `tfschema:"vault_name"`
	KeyVaultType string                      `tfschema:"key_vault_type"`
	Visibility   string                      `tfschema:"visibility"`
	ActiveKey    []HcpOpenShiftClusterKmsKey `tfschema:"active_key"`
}

type HcpOpenShiftClusterKmsKey struct {
	Name    string `tfschema:"name"`
	Version string `tfschema:"version"`
}

type HcpOpenShiftClusterImageDigestMirror struct {
	Source  string   `tfschema:"source"`
	Mirrors []string `tfschema:"mirrors"`
}

type HcpOpenShiftClusterImageRegistryProfile struct {
	State string `tfschema:"state"`
}
