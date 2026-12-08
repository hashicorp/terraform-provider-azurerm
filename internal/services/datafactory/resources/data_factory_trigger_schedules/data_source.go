// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package data_factory_trigger_schedules

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Azure/go-autorest/autorest"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/datafactory/2018-06-01/factories"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	datafactoryclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/datafactory/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

type TriggerSchedulesDataSourceModel struct {
	DataFactoryID string   `tfschema:"data_factory_id"`
	Items         []string `tfschema:"items"`
}

func (d DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"data_factory_id": {
			Description:  "The ID of the Azure Data Factory to fetch trigger schedules from.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: factories.ValidateFactoryID,
		},
	}
}

func (d DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"items": {
			Description: "A list of trigger schedule names available in this Azure Data Factory.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},
	}
}

func (d DataSource) ModelObject() any {
	return &TriggerSchedulesDataSourceModel{}
}

func (d DataSource) ResourceType() string {
	return "azurerm_data_factory_trigger_schedules"
}

func (d DataSource) Description() string {
	return "Use this data source to access information about all existing trigger schedules in Azure Data Factory."
}

func (d DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			var model TriggerSchedulesDataSourceModel
			if err := metadata.Decode(&model); err != nil {
				return err
			}

			client := datafactoryclient.From(metadata.Client).TriggersClient

			dataFactoryId, err := factories.ParseFactoryID(model.DataFactoryID)
			if err != nil {
				return err
			}

			iter, err := client.ListByFactoryComplete(ctx, dataFactoryId.ResourceGroupName, dataFactoryId.FactoryName)
			if err != nil {
				if v, ok := errors.AsType[autorest.DetailedError](err); ok {
					if response.WasNotFound(v.Response) {
						return fmt.Errorf("fetching triggers list for %s", dataFactoryId)
					}
				} else {
					return fmt.Errorf("fetching triggers list for %s: %+v", dataFactoryId, err)
				}
				return fmt.Errorf("fetching triggers list for %s: %+v", dataFactoryId, err)
			}

			triggers := []string{}
			for iter.NotDone() {
				trigger := iter.Value()
				triggers = append(triggers, *trigger.Name)
				if err := iter.NextWithContext(ctx); err != nil {
					return fmt.Errorf("fetching triggers list from Azure Data Factory %q, advancing iterator failed: %+v", dataFactoryId.ID(), err)
				}
			}

			metadata.SetID(dataFactoryId)
			model.Items = triggers

			return metadata.Encode(&model)
		},
	}
}
