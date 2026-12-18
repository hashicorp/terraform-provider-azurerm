// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package oracle_gi_minor_versions

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/oracledatabase/2025-09-01/giminorversions"
	"github.com/hashicorp/go-azure-sdk/resource-manager/oracledatabase/2025-09-01/giversions"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	oracleclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/oracle/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

type GiMinorVersionsModel struct {
	Location                        string                `tfschema:"location"`
	GridInfrastructureVersion       string                `tfschema:"grid_infrastructure_version"`
	ShapeFamily                     string                `tfschema:"shape_family"`
	Zone                            string                `tfschema:"zone"`
	GridInfrastructureMinorVersions []GiMinorVersionModel `tfschema:"versions"`
}

type GiMinorVersionModel struct {
	Id            string `tfschema:"id"`
	Name          string `tfschema:"name"`
	Version       string `tfschema:"version"`
	GridImageOcid string `tfschema:"grid_image_ocid"`
}

func (d DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"location": commonschema.Location(),

		"grid_infrastructure_version": {
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringIsNotEmpty,
			Description:  "The Oracle Grid Infrastructure version to list minor versions for, such as 26.0.0.0.",
		},

		"shape_family": {
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringInSlice(giminorversions.PossibleValuesForShapeFamily(), false),
			Description:  "Filter the minor versions by shape family. Possible values are 'EXADATA' and 'EXADB_XS'.",
		},

		"zone": {
			Type:        pluginsdk.TypeString,
			Optional:    true,
			Description: "The Azure availability zone to query. Required in regions that support availability zones.",
		},
	}
}

func (d DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"versions": {
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Description: "A list of available Oracle Grid Infrastructure minor versions and their properties.",
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"id": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},

					"name": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},

					"version": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},

					"grid_image_ocid": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
				},
			},
		},
	}
}

func (d DataSource) ModelObject() any {
	return &GiMinorVersionsModel{}
}

func (d DataSource) ResourceType() string {
	return "azurerm_oracle_gi_minor_versions"
}

func (d DataSource) Description() string {
	return "Use this data source to find the Oracle Grid Infrastructure minor versions and their image OCIDs for a given Grid Infrastructure version."
}

func (d DataSource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return giminorversions.ValidateGiVersionID
}

func (d DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := oracleclient.From(metadata.Client).OracleClient
			subscriptionId := account.From(metadata.Client).SubscriptionId

			state := GiMinorVersionsModel{
				GridInfrastructureMinorVersions: make([]GiMinorVersionModel, 0),
			}
			if err := metadata.Decode(&state); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			shapeFamily := giminorversions.ShapeFamily(state.ShapeFamily)
			options := giminorversions.DefaultListByParentOperationOptions()
			options.ShapeFamily = pointer.To(shapeFamily)
			if state.Zone != "" {
				options.Zone = &state.Zone
			}

			locationId := giversions.NewLocationID(subscriptionId, state.Location)
			versionName, err := gridInfrastructureVersionName(ctx, client.GiVersions, locationId, state.GridInfrastructureVersion, shapeFamily, options.Zone)
			if err != nil {
				return err
			}

			id := giminorversions.NewGiVersionID(subscriptionId, state.Location, versionName)
			resp, err := client.GiMinorVersions.ListByParent(ctx, id, options)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return fmt.Errorf("%s was not found", id)
				}
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			if model := resp.Model; model != nil {
				for _, element := range *model {
					if props := element.Properties; props != nil {
						state.GridInfrastructureMinorVersions = append(state.GridInfrastructureMinorVersions, GiMinorVersionModel{
							Id:            pointer.From(element.Id),
							Name:          pointer.From(element.Name),
							Version:       props.Version,
							GridImageOcid: pointer.From(props.GridImageOcid),
						})
					}
				}
			}

			metadata.SetID(id)

			return metadata.Encode(&state)
		},
	}
}

func gridInfrastructureVersionName(ctx context.Context, client *giversions.GiVersionsClient, locationId giversions.LocationId, version string, shapeFamily giminorversions.ShapeFamily, zone *string) (string, error) {
	// The major-version API filters by system shape, while the minor-version API filters by shape family.
	shapes := []giversions.SystemShapes{giversions.SystemShapesExadataPointXNineM, giversions.SystemShapesExadataPointXOneOneM}
	if shapeFamily == giminorversions.ShapeFamilyEXADBXS {
		shapes = []giversions.SystemShapes{giversions.SystemShapesExaDbXS}
	}

	for _, shape := range shapes {
		versions, err := client.ListByLocationComplete(ctx, locationId, giversions.ListByLocationOperationOptions{
			Shape: pointer.To(shape),
			Zone:  zone,
		})
		if err != nil {
			return "", fmt.Errorf("listing Grid Infrastructure versions for %s in %s: %+v", shape, locationId, err)
		}

		for _, candidate := range versions.Items {
			if candidate.Properties != nil && candidate.Properties.Version == version && pointer.From(candidate.Name) != "" {
				return *candidate.Name, nil
			}
		}
	}

	return "", fmt.Errorf("Grid Infrastructure version %q was not found for shape family %q in %s", version, shapeFamily, locationId)
}
