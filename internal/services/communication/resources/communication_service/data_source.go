// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package communication_service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-sdk/resource-manager/communication/2026-03-18/communicationservices"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	communicationclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/communication/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/communication/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

var _ sdk.DataSource = DataSource{}

type DataSource struct{}

type CommunicationServiceDataSourceModel struct {
	Name                      string                                     `tfschema:"name"`
	ResourceGroupName         string                                     `tfschema:"resource_group_name"`
	DataLocation              string                                     `tfschema:"data_location"`
	PrimaryConnectionString   string                                     `tfschema:"primary_connection_string"`
	PrimaryKey                string                                     `tfschema:"primary_key"`
	SecondaryConnectionString string                                     `tfschema:"secondary_connection_string"`
	SecondaryKey              string                                     `tfschema:"secondary_key"`
	Tags                      map[string]string                          `tfschema:"tags"`
	HostName                  string                                     `tfschema:"hostname"`
	Identity                  []identity.ModelSystemAssignedUserAssigned `tfschema:"identity"`
	ImmutableResourceId       string                                     `tfschema:"immutable_resource_id"`
}

func (DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of this Communication Service.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validate.CommunicationServiceName,
		},

		"resource_group_name": commonschema.ResourceGroupNameForDataSource(),
	}
}

func (DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"data_location": {
			Description: "The location where the Communication Service stores its data at rest.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"primary_connection_string": {
			Description: "The primary connection string of the Communication Service.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
			Sensitive:   true,
		},

		"primary_key": {
			Description: "The primary key of the Communication Service.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
			Sensitive:   true,
		},

		"secondary_connection_string": {
			Description: "The secondary connection string of the Communication Service.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
			Sensitive:   true,
		},

		"secondary_key": {
			Description: "The secondary key of the Communication Service.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
			Sensitive:   true,
		},

		"tags": commonschema.TagsDataSource(),

		"hostname": {
			Description: "The hostname of the Communication Service.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"identity": commonschema.SystemAssignedUserAssignedIdentityComputed(),

		"immutable_resource_id": {
			Description: "The immutable resource ID of the Communication Service.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}

func (DataSource) ModelObject() any {
	return &CommunicationServiceDataSourceModel{}
}

func (DataSource) ResourceType() string {
	return "azurerm_communication_service"
}

func (DataSource) Description() string {
	return "Use this data source to access information about an existing Communication Service."
}

func (DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := communicationclient.From(metadata.Client).ServiceClient
			subscriptionId := account.From(metadata.Client).SubscriptionId

			var state CommunicationServiceDataSourceModel
			if err := metadata.Decode(&state); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			id := communicationservices.NewCommunicationServiceID(subscriptionId, state.ResourceGroupName, state.Name)

			resp, err := client.Get(ctx, id)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return fmt.Errorf("%s was not found", id)
				}

				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			if model := resp.Model; model != nil {
				if props := model.Properties; props != nil {
					state.DataLocation = props.DataLocation
					state.HostName = pointer.From(props.HostName)
					state.ImmutableResourceId = pointer.From(props.ImmutableResourceId)
				}

				flattenedIdentity, err := identity.FlattenLegacySystemAndUserAssignedMapToModel(model.Identity)
				if err != nil {
					return fmt.Errorf("flattening `identity`: %+v", err)
				}
				state.Identity = flattenedIdentity

				state.Tags = pointer.From(model.Tags)
			}

			keysResp, err := client.ListKeys(ctx, id)
			if err != nil {
				log.Printf("[WARN] listing keys for %s: %+v", id, err)
			} else if model := keysResp.Model; model != nil {
				state.PrimaryConnectionString = pointer.From(model.PrimaryConnectionString)
				state.PrimaryKey = pointer.From(model.PrimaryKey)
				state.SecondaryConnectionString = pointer.From(model.SecondaryConnectionString)
				state.SecondaryKey = pointer.From(model.SecondaryKey)
			}

			metadata.SetID(id)

			return metadata.Encode(&state)
		},
	}
}
