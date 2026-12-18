// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitive_account_capability_host_agents

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/accountcapabilityhost"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/accountconnectionresource"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	connectionRequiredWith := []string{
		"storage_connection_id",
		"thread_storage_connection_id",
		"vector_store_connection_id",
	}

	return map[string]*pluginsdk.Schema{
		"cognitive_account_id": commonschema.ResourceIDReferenceRequiredForceNew(&accountcapabilityhost.AccountId{}, "Cognitive Account"),

		"ai_services_connection_id": {
			Description:  "The ID of a Cognitive Services Account Connection used to provide AI services (e.g. Azure OpenAI model deployments).",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: accountconnectionresource.ValidateConnectionID,
		},

		"subnet_id": commonschema.ResourceIDReferenceOptionalForceNew(&commonids.SubnetId{}, "Subnet used to set up the Capability Host"),

		"description": {
			Description:  "The description of the Cognitive Services Account Capability Host.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"storage_connection_id": {
			Description:  "The ID of a Cognitive Services Account Connection used for file storage.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: accountconnectionresource.ValidateConnectionID,
			RequiredWith: connectionRequiredWith,
		},

		"thread_storage_connection_id": {
			Description:  "The ID of a Cognitive Services Account Connection used for thread (conversation) storage.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: accountconnectionresource.ValidateConnectionID,
			RequiredWith: connectionRequiredWith,
		},

		"vector_store_connection_id": {
			Description:  "The ID of a Cognitive Services Account Connection used as a vector store.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: accountconnectionresource.ValidateConnectionID,
			RequiredWith: connectionRequiredWith,
		},
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}

func (r Resource) CustomizeDiff() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			d := metadata.ResourceDiff
			if d == nil || !d.NewValueKnown("cognitive_account_id") {
				return nil
			}

			accountID, err := accountcapabilityhost.ParseAccountID(d.Get("cognitive_account_id").(string))
			if err != nil {
				return err
			}

			props := []string{
				"ai_services_connection_id",
				"storage_connection_id",
				"thread_storage_connection_id",
				"vector_store_connection_id",
			}

			for _, propertyName := range props {
				if !d.NewValueKnown(propertyName) {
					continue
				}

				input := d.Get(propertyName).(string)
				if input == "" {
					continue
				}

				connectionID, err := accountconnectionresource.ParseConnectionID(input)
				if err != nil {
					return err
				}

				connectionAccountID := accountcapabilityhost.NewAccountID(connectionID.SubscriptionId, connectionID.ResourceGroupName, connectionID.AccountName)
				if resourceids.Match(&connectionAccountID, accountID) {
					return fmt.Errorf("`%s` contains the connection `%s` which does not belong to the Cognitive Account `%s`", propertyName, input, accountID.ID())
				}
			}

			return nil
		},
	}
}
