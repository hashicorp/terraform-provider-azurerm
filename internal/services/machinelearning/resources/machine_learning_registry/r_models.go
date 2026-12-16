// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package machine_learning_registry

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
)

type MachineLearningRegistryModel struct {
	Name                                                    string                                     `tfschema:"name"`
	ResourceGroupName                                       string                                     `tfschema:"resource_group_name"`
	Location                                                string                                     `tfschema:"location"`
	Identity                                                []identity.ModelSystemAssignedUserAssigned `tfschema:"identity"`
	PublicNetworkAccess                                     string                                     `tfschema:"public_network_access"`
	SystemCreatedStorageAccountType                         string                                     `tfschema:"system_created_storage_account_type"`
	SystemCreatedStorageAccountHierarchicalNamespaceEnabled bool                                       `tfschema:"system_created_storage_account_hierarchical_namespace_enabled"`
	SystemCreatedStorageAccountId                           string                                     `tfschema:"system_created_storage_account_id"`
	SystemCreatedStorageAccountName                         string                                     `tfschema:"system_created_storage_account_name"`
	SystemCreatedContainerRegistryId                        string                                     `tfschema:"system_created_container_registry_id"`
	SystemCreatedContainerRegistryName                      string                                     `tfschema:"system_created_container_registry_name"`
	ReplicationRegion                                       []ReplicationRegion                        `tfschema:"replication_region"`
	DiscoveryUrl                                            string                                     `tfschema:"discovery_url"`
	IntellectualPropertyPublisher                           string                                     `tfschema:"intellectual_property_publisher"`
	MachineLearningFlowRegistryUri                          string                                     `tfschema:"machine_learning_flow_registry_uri"`
	ManagedResourceGroup                                    string                                     `tfschema:"managed_resource_group_id"`
	Tags                                                    map[string]string                          `tfschema:"tags"`
}

func (r Resource) ModelObject() any {
	return &MachineLearningRegistryModel{}
}
