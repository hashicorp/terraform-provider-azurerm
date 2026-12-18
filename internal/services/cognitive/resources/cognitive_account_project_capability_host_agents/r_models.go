// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitive_account_project_capability_host_agents

func (r Resource) ModelObject() any {
	return &CognitiveAccountProjectCapabilityHostAgentsModel{}
}

type CognitiveAccountProjectCapabilityHostAgentsModel struct {
	CognitiveAccountProjectID              string `tfschema:"cognitive_account_project_id"`
	CognitiveAccountCapabilityHostAgentsID string `tfschema:"cognitive_account_capability_host_agents_id"`
	AIServicesConnectionID                 string `tfschema:"ai_services_connection_id"`
	StorageConnectionID                    string `tfschema:"storage_connection_id"`
	ThreadStorageConnectionID              string `tfschema:"thread_storage_connection_id"`
	VectorStoreConnectionID                string `tfschema:"vector_store_connection_id"`
}
