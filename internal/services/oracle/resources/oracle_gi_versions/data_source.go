// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package oracle_gi_versions

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/oracledatabase/2025-09-01/exadbvmclusters"
	"github.com/hashicorp/go-azure-sdk/resource-manager/oracledatabase/2025-09-01/giversions"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	oracleclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/oracle/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

type GiVersionsModel struct {
	Versions       []string `tfschema:"versions"`
	Location       string   `tfschema:"location"`
	Shape          string   `tfschema:"shape"`
	ShapeAttribute string   `tfschema:"shape_attribute"`
	Zone           string   `tfschema:"zone"`
}

func (d DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"location": commonschema.Location(),
		"shape": {
			Description:  "The model name of the Cloud Exadata Infrastructure resource. This is used to filter out the available GI versions compatible with the given model.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringInSlice(giversions.PossibleValuesForSystemShapes(), false),
		},
		"shape_attribute": {
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringInSlice(exadbvmclusters.PossibleValuesForShapeAttribute(), false),
			Description:  "Filters the result for the given Shape Attribute. Possible values are 'BLOCK_STORAGE' or 'SMART_STORAGE'.",
		},
		"zone": {
			Description: "The Azure zone for the Cloud Exadata Infrastructure, used to filter the available GI versions within a given zone.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
		},
	}
}

func (d DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"versions": {
			Description: "A list of valid GI software versions.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},
	}
}

func (d DataSource) ModelObject() any {
	return &GiVersionsModel{}
}

func (d DataSource) ResourceType() string {
	return "azurerm_oracle_gi_versions"
}

func (d DataSource) Description() string {
	return "This data source provides the list of GI Versions in Oracle Cloud Infrastructure Database service."
}

func (d DataSource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return giversions.ValidateGiVersionID
}

func (d DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := oracleclient.From(metadata.Client).OracleClient.GiVersions
			subscriptionId := account.From(metadata.Client).SubscriptionId

			var state GiVersionsModel
			if err := metadata.Decode(&state); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			id := giversions.NewLocationID(subscriptionId,
				state.Location)

			options := giversions.ListByLocationOperationOptions{}
			if state.Shape != "" {
				options.Shape = pointer.ToEnum[giversions.SystemShapes](state.Shape)
			}
			if state.Zone != "" {
				options.Zone = &state.Zone
			}

			if state.Shape == "" || state.Zone == "" {
				log.Printf("[WARN] GI Versions data source: Shape or Zone parameter is empty. This may result in unfiltered results from the API. Consider specifying both Shape and Zone for more precise version filtering.")
			}

			resp, err := client.ListByLocation(ctx, id, options)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return fmt.Errorf("%s was not found", id)
				}
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			if model := resp.Model; model != nil {
				for _, element := range *model {
					if props := element.Properties; props != nil {
						state.Versions = append(state.Versions, props.Version)
					}
				}
			}

			metadata.SetID(id)

			return metadata.Encode(&state)
		},
	}
}
