// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"fmt"

	"github.com/hashicorp/go-azure-sdk/resource-manager/containerinstance/2025-09-01/containerinstance"
	containerregistry_v2019_06_01_preview "github.com/hashicorp/go-azure-sdk/resource-manager/containerregistry/2019-06-01-preview"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerregistry/2023-07-01/cacherules"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerregistry/2023-07-01/credentialsets"
	containerregistry "github.com/hashicorp/go-azure-sdk/resource-manager/containerregistry/2025-11-01"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2019-08-01/containerservices"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2025-07-01/deploymentsafeguards"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-06-01/autoupgradeprofiles"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-06-01/fleetmanagednamespaces"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-06-01/fleetmembers"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-06-01/fleetupdatestrategies"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-06-01/gates"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-06-01/updateruns"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-07-01/agentpools"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-07-01/maintenanceconfigurations"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-07-01/managedclusters"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-07-01/snapshots"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-07-01/trustedaccess"
	"github.com/hashicorp/go-azure-sdk/resource-manager/kubernetesconfiguration/2024-11-01/extensions"
	"github.com/hashicorp/go-azure-sdk/resource-manager/kubernetesconfiguration/2025-04-01/fluxconfiguration"
	"github.com/hashicorp/go-azure-sdk/sdk/client/resourcemanager"
	"github.com/hashicorp/go-azure-sdk/sdk/environments"
	"github.com/hashicorp/terraform-provider-azurerm/internal/common"
)

type Client struct {
	AgentPoolsClient        *agentpools.AgentPoolsClient
	ContainerInstanceClient *containerinstance.ContainerInstanceClient
	CacheRulesClient        *cacherules.CacheRulesClient
	CredentialSetsClient    *credentialsets.CredentialSetsClient
	ContainerRegistryClient *containerregistry.Client
	// v2019_06_01_preview is needed for container registry agent pools and tasks
	ContainerRegistryClient_v2019_06_01_preview *containerregistry_v2019_06_01_preview.Client
	DeploymentSafeguardsClient                  *deploymentsafeguards.DeploymentSafeguardsClient
	FleetAutoUpgradeProfilesClient              *autoupgradeprofiles.AutoUpgradeProfilesClient
	FleetManagedNamespacesClient                *fleetmanagednamespaces.FleetManagedNamespacesClient
	FleetGatesClient                            *gates.GatesClient
	FleetMembersClient                          *fleetmembers.FleetMembersClient
	FleetUpdateRunsClient                       *updateruns.UpdateRunsClient
	FleetUpdateStrategiesClient                 *fleetupdatestrategies.FleetUpdateStrategiesClient
	KubernetesClustersClient                    *managedclusters.ManagedClustersClient
	KubernetesExtensionsClient                  *extensions.ExtensionsClient
	KubernetesFluxConfigurationClient           *fluxconfiguration.FluxConfigurationClient
	MaintenanceConfigurationsClient             *maintenanceconfigurations.MaintenanceConfigurationsClient
	ServicesClient                              *containerservices.ContainerServicesClient
	SnapshotClient                              *snapshots.SnapshotsClient
	TrustedAccessClient                         *trustedaccess.TrustedAccessClient
	Environment                                 environments.Environment
}

func NewContainersClient(o *common.ClientOptions) (*Client, error) {
	containerInstanceClient, err := containerinstance.NewContainerInstanceClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Container Instance client : %+v", err)
	}
	o.Configure(containerInstanceClient.Client, o.Authorizers.ResourceManager)

	containerRegistryClient_v2019_06_01_preview, err := containerregistry_v2019_06_01_preview.NewClientWithBaseURI(o.Environment.ResourceManager, func(c *resourcemanager.Client) {
		o.Configure(c, o.Authorizers.ResourceManager)
	})
	if err != nil {
		return nil, err
	}

	containerRegistryClient, err := containerregistry.NewClientWithBaseURI(o.Environment.ResourceManager, func(c *resourcemanager.Client) {
		o.Configure(c, o.Authorizers.ResourceManager)
	})
	if err != nil {
		return nil, err
	}

	cacheRulesClient, err := cacherules.NewCacheRulesClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Cache Rules client: %+v", err)
	}
	o.Configure(cacheRulesClient.Client, o.Authorizers.ResourceManager)

	credentialSetsClient, err := credentialsets.NewCredentialSetsClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Credential Sets client: %+v", err)
	}
	o.Configure(credentialSetsClient.Client, o.Authorizers.ResourceManager)

	// AKS
	deploymentSafeguardsClient, err := deploymentsafeguards.NewDeploymentSafeguardsClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Deployment Safeguards Client: %+v", err)
	}
	o.Configure(deploymentSafeguardsClient.Client, o.Authorizers.ResourceManager)

	fleetAutoUpgradeProfilesClient, err := autoupgradeprofiles.NewAutoUpgradeProfilesClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Fleet Auto Upgrade Profiles Client: %+v", err)
	}
	o.Configure(fleetAutoUpgradeProfilesClient.Client, o.Authorizers.ResourceManager)

	fleetManagedNamespacesClient, err := fleetmanagednamespaces.NewFleetManagedNamespacesClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Fleet Managed Namespaces Client: %+v", err)
	}
	o.Configure(fleetManagedNamespacesClient.Client, o.Authorizers.ResourceManager)

	fleetGatesClient, err := gates.NewGatesClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Fleet Gates Client: %+v", err)
	}
	o.Configure(fleetGatesClient.Client, o.Authorizers.ResourceManager)

	fleetMembersClient, err := fleetmembers.NewFleetMembersClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Fleet Members Client: %+v", err)
	}
	o.Configure(fleetMembersClient.Client, o.Authorizers.ResourceManager)

	fleetUpdateRunsClient, err := updateruns.NewUpdateRunsClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Fleet Update Runs Client: %+v", err)
	}
	o.Configure(fleetUpdateRunsClient.Client, o.Authorizers.ResourceManager)

	fleetUpdateStrategiesClient, err := fleetupdatestrategies.NewFleetUpdateStrategiesClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Fleet Update Strategies Client: %+v", err)
	}
	o.Configure(fleetUpdateStrategiesClient.Client, o.Authorizers.ResourceManager)

	kubernetesClustersClient, err := managedclusters.NewManagedClustersClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Kubernetes Clusters Client: %+v", err)
	}
	o.Configure(kubernetesClustersClient.Client, o.Authorizers.ResourceManager)

	kubernetesExtensionsClient, err := extensions.NewExtensionsClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building KubernetesExtensions Client: %+v", err)
	}
	o.Configure(kubernetesExtensionsClient.Client, o.Authorizers.ResourceManager)

	fluxConfigurationClient, err := fluxconfiguration.NewFluxConfigurationClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Flux Configuration Client: %+v", err)
	}
	o.Configure(fluxConfigurationClient.Client, o.Authorizers.ResourceManager)

	agentPoolsClient, err := agentpools.NewAgentPoolsClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Agent Pools Client: %+v", err)
	}
	o.Configure(agentPoolsClient.Client, o.Authorizers.ResourceManager)

	maintenanceConfigurationsClient, err := maintenanceconfigurations.NewMaintenanceConfigurationsClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Maintenance Configurations Client: %+v", err)
	}
	o.Configure(maintenanceConfigurationsClient.Client, o.Authorizers.ResourceManager)

	servicesClient, err := containerservices.NewContainerServicesClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Services Client: %+v", err)
	}
	o.Configure(servicesClient.Client, o.Authorizers.ResourceManager)

	snapshotClient, err := snapshots.NewSnapshotsClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Snapshot Client: %+v", err)
	}
	o.Configure(snapshotClient.Client, o.Authorizers.ResourceManager)

	trustedAccessClient, err := trustedaccess.NewTrustedAccessClientWithBaseURI(o.Environment.ResourceManager)
	if err != nil {
		return nil, fmt.Errorf("building Trusted Access Client: %+v", err)
	}
	o.Configure(trustedAccessClient.Client, o.Authorizers.ResourceManager)

	return &Client{
		AgentPoolsClient:                            agentPoolsClient,
		ContainerInstanceClient:                     containerInstanceClient,
		CacheRulesClient:                            cacheRulesClient,
		CredentialSetsClient:                        credentialSetsClient,
		ContainerRegistryClient:                     containerRegistryClient,
		ContainerRegistryClient_v2019_06_01_preview: containerRegistryClient_v2019_06_01_preview,
		DeploymentSafeguardsClient:                  deploymentSafeguardsClient,
		FleetAutoUpgradeProfilesClient:              fleetAutoUpgradeProfilesClient,
		FleetManagedNamespacesClient:                fleetManagedNamespacesClient,
		FleetGatesClient:                            fleetGatesClient,
		FleetMembersClient:                          fleetMembersClient,
		FleetUpdateRunsClient:                       fleetUpdateRunsClient,
		FleetUpdateStrategiesClient:                 fleetUpdateStrategiesClient,
		KubernetesClustersClient:                    kubernetesClustersClient,
		KubernetesExtensionsClient:                  kubernetesExtensionsClient,
		KubernetesFluxConfigurationClient:           fluxConfigurationClient,
		MaintenanceConfigurationsClient:             maintenanceConfigurationsClient,
		ServicesClient:                              servicesClient,
		SnapshotClient:                              snapshotClient,
		TrustedAccessClient:                         trustedAccessClient,
		Environment:                                 o.Environment,
	}, nil
}
