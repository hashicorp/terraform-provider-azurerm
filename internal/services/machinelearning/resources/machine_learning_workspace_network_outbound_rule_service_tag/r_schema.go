// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package machine_learning_workspace_network_outbound_rule_service_tag

import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/machinelearningservices/2025-06-01/managednetwork"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the Machine Learning Workspace Network Outbound Rule Service Tag.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"workspace_id": {
			Description:  "The ID of the Machine Learning Workspace.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: managednetwork.ValidateWorkspaceID,
		},

		"service_tag": {
			Description: "The fully qualified domain name to allow for outbound traffic.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ValidateFunc: validation.StringInSlice([]string{
				"AppConfiguration",
				"AppService",
				"AzureActiveDirectory",
				"AzureAdvancedThreatProtection",
				"AzureArcInfrastructure",
				"AzureAttestation",
				"AzureBackup",
				"AzureBotService",
				"AzureContainerRegistry",
				"AzureCosmosDB",
				"AzureDataLake",
				"AzureDevSpaces",
				"AzureInformationProtection",
				"AzureIoTHub",
				"AzureKeyVault",
				"AzureManagedGrafana",
				"AzureMonitor",
				"AzureOpenDatasets",
				"AzurePlatformDNS",
				"AzurePlatformIMDS",
				"AzurePlatformLKM",
				"AzureResourceManager",
				"AzureSignalR",
				"AzureSiteRecovery",
				"AzureSpringCloud",
				"AzureStack",
				"AzureUpdateDelivery",
				"DataFactoryManagement",
				"EventHub",
				"GuestAndHybridManagement",
				"M365ManagementActivityApi",
				"M365ManagementActivityApi",
				"MicrosoftAzureFluidRelay",
				"MicrosoftCloudAppSecurity",
				"MicrosoftContainerRegistry",
				"PowerPlatformInfra",
				"ServiceBus",
				"Sql",
				"Storage",
				"WindowsAdminCenter",
				"AppServiceManagement",
				"AutonomousDevelopmentPlatform",
				"AzureActiveDirectoryDomainServices",
				"AzureCloud",
				"AzureConnectors",
				"AzureContainerAppsService",
				"AzureDatabricks",
				"AzureDeviceUpdate",
				"AzureEventGrid",
				"AzureFrontDoor.Frontend",
				"AzureFrontDoor.Backend",
				"AzureFrontDoor.FirstParty",
				"AzureHealthcareAPIs",
				"AzureLoadBalancer",
				"AzureMachineLearning",
				"AzureSphere",
				"AzureWebPubSub",
				"BatchNodeManagement",
				"ChaosStudio",
				"CognitiveServicesFrontend",
				"CognitiveServicesManagement",
				"DataFactory",
				"Dynamics365ForMarketingEmail",
				"Dynamics365BusinessCentral",
				"EOPExternalPublishedIPs",
				"Internet",
				"LogicApps",
				"Marketplace",
				"MicrosoftDefenderForEndpoint",
				"PowerBI",
				"PowerQueryOnline",
				"ServiceFabric",
				"SqlManagement",
				"StorageSyncService",
				"WindowsVirtualDesktop",
				"VirtualNetwork",
			}, false),
		},

		"protocol": {
			Description:  "The network protocol.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringInSlice([]string{"*", "TCP", "UDP", "ICMP"}, false),
		},

		"port_ranges": {
			Description:  "Which ports traffic will be allowed by this rule. You can specify a single port (e.g. `80`), a port range (e.g. `1024-655535`) or a comma-separated list of single ports and/or port ranges (e.g. `80,1024-655535`). `*` can be used to allow traffic on any port.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}
