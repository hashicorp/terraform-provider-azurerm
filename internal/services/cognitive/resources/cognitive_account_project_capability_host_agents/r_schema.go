// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitive_account_project_capability_host_agents

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/accountcapabilityhost"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/projectcapabilityhost"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/projectconnectionresource"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"cognitive_account_project_id": commonschema.ResourceIDReferenceRequiredForceNew(&projectcapabilityhost.ProjectId{}, "Cognitive Account Project"),

		"cognitive_account_capability_host_agents_id": commonschema.ResourceIDReferenceRequiredForceNew(&accountcapabilityhost.CapabilityHostId{}, "Cognitive Account Capability Host of kind `Agents`"),

		"ai_services_connection_id": r.connectionIDSchema(false, "A Cognitive Services Account Project Connection ID used to provide model deployments (e.g. Azure Cognitive Account with Kind `OpenAI`)."),

		"storage_connection_id": r.connectionIDSchema(true, "A Cognitive Services Account Project Connection ID used for file storage (e.g. Azure Storage Account)."),

		"thread_storage_connection_id": r.connectionIDSchema(true, "A Cognitive Services Account Project Connection ID used to store agent definitions and conversation history (e.g. Azure Cosmos DB)."),

		"vector_store_connection_id": r.connectionIDSchema(true, "A Cognitive Services Account Project Connection ID used as vector stores (e.g. Azure AI Search)."),
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}

func (r Resource) connectionIDSchema(required bool, description string) *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Description:  description,
		Type:         pluginsdk.TypeString,
		Required:     required,
		Optional:     !required,
		ForceNew:     true,
		ValidateFunc: projectconnectionresource.ValidateProjectConnectionID,
	}
}

func (r Resource) CustomizeDiff() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			d := metadata.ResourceDiff
			if d == nil || !d.NewValueKnown("cognitive_account_project_id") {
				return nil
			}

			projectID, err := projectcapabilityhost.ParseProjectID(d.Get("cognitive_account_project_id").(string))
			if err != nil {
				return err
			}

			connectionProperties := []string{
				"ai_services_connection_id",
				"storage_connection_id",
				"thread_storage_connection_id",
				"vector_store_connection_id",
			}

			for _, propertyName := range connectionProperties {
				if !d.NewValueKnown(propertyName) {
					continue
				}

				input := d.Get(propertyName).(string)
				if input == "" {
					continue
				}

				connectionID, err := projectconnectionresource.ParseProjectConnectionID(input)
				if err != nil {
					return err
				}

				connectionProjectID := projectcapabilityhost.NewProjectID(connectionID.SubscriptionId, connectionID.ResourceGroupName, connectionID.AccountName, connectionID.ProjectName)
				if !strings.EqualFold(connectionProjectID.ID(), projectID.ID()) {
					return fmt.Errorf("`%s` contains the connection `%s` which does not belong to the Cognitive Account Project `%s`", propertyName, input, projectID.ID())
				}
			}

			return nil
		},
	}
}
