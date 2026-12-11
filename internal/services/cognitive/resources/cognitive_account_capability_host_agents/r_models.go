// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitive_account_capability_host_agents

func (r Resource) ModelObject() any {
	return &CognitiveAccountCapabilityHostAgentsModel{}
}

type CognitiveAccountCapabilityHostAgentsModel struct {
	CognitiveAccountID        string `tfschema:"cognitive_account_id"`
	AiServicesConnectionID    string `tfschema:"ai_services_connection_id"`
	SubnetID                  string `tfschema:"subnet_id"`
	Description               string `tfschema:"description"`
	StorageConnectionID       string `tfschema:"storage_connection_id"`
	ThreadStorageConnectionID string `tfschema:"thread_storage_connection_id"`
	VectorStoreConnectionID   string `tfschema:"vector_store_connection_id"`
}
