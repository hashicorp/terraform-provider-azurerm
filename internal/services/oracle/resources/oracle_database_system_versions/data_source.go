// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package oracle_database_system_versions

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/oracledatabase/2025-09-01/dbversions"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	oracleClient "github.com/hashicorp/terraform-provider-azurerm/internal/services/oracle/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

type DatabaseVersionsModel struct {
	Location                       string                     `tfschema:"location"`
	DatabaseSoftwareImageSupported bool                       `tfschema:"database_software_image_supported"`
	DatabaseSystemShape            string                     `tfschema:"database_system_shape"`
	ShapeFamily                    string                     `tfschema:"shape_family"`
	StorageManagement              string                     `tfschema:"storage_management"`
	UpgradeSupported               bool                       `tfschema:"upgrade_supported"`
	Versions                       []DatabaseVersionItemModel `tfschema:"versions"`
}

type DatabaseVersionItemModel struct {
	Name                       string `tfschema:"name"`
	LatestVersion              bool   `tfschema:"latest_version"`
	PluggableDatabaseSupported bool   `tfschema:"pluggable_database_supported"`
	Version                    string `tfschema:"version"`
}

func (d DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"location": commonschema.Location(),

		// Optional filters

		"database_software_image_supported": {
			Description: "Whether to filter the results to the set of Oracle Database versions that are supported for the database software images.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
		},
		"database_system_shape": {
			Description:   "If provided, filters the results to the set of database versions which are supported for the given shape.",
			Type:          pluginsdk.TypeString,
			Optional:      true,
			ValidateFunc:  validation.StringInSlice(dbversions.PossibleValuesForBaseDbSystemShapes(), false),
			ConflictsWith: []string{"shape_family"},
		},
		"shape_family": {
			Description:   "If provided, filters the results to the set of database versions which are supported for the given shape family.",
			Type:          pluginsdk.TypeString,
			Optional:      true,
			ValidateFunc:  validation.StringInSlice(dbversions.PossibleValuesForShapeFamilyType(), false),
			ConflictsWith: []string{"database_system_shape"},
		},
		"storage_management": {
			Description:  "The database system storage management option. Used to list database versions available for that storage manager.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringInSlice(dbversions.PossibleValuesForStorageManagementType(), false),
		},
		"upgrade_supported": {
			Description: "Whether to filter the results to the set of database versions which are supported for upgrade.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
		},
	}
}

func (d DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"versions": {
			Description: "A list of available Oracle Database versions and their properties.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "The name of the Oracle Database version.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
					"latest_version": {
						Description: "Whether this version of the Oracle Database software is the latest version for a release.",
						Type:        pluginsdk.TypeBool,
						Computed:    true,
					},
					"pluggable_database_supported": {
						Description: "Whether this version of the Oracle Database software supports pluggable databases.",
						Type:        pluginsdk.TypeBool,
						Computed:    true,
					},
					"version": {
						Description: "The value of the Oracle Database version.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},
	}
}

func (d DataSource) ModelObject() any {
	return &DatabaseVersionsModel{}
}

func (d DataSource) ResourceType() string {
	return "azurerm_oracle_database_system_versions"
}

func (d DataSource) Description() string {
	return "Use this data source to access information about existing Oracle Database Systems Versions."
}

func (d DataSource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return dbversions.ValidateDbSystemDbVersionID
}

func (d DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := oracleClient.From(metadata.Client).OracleClient.DbVersions
			subscriptionId := account.From(metadata.Client).SubscriptionId

			var state DatabaseVersionsModel
			if err := metadata.Decode(&state); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			id := dbversions.NewLocationID(subscriptionId, location.Normalize(state.Location))

			options := dbversions.DefaultListByLocationOperationOptions()

			options.IsDatabaseSoftwareImageSupported = pointer.To(state.DatabaseSoftwareImageSupported)
			options.IsUpgradeSupported = pointer.To(state.UpgradeSupported)

			if state.DatabaseSystemShape != "" {
				options.DbSystemShape = pointer.ToEnum[dbversions.BaseDbSystemShapes](state.DatabaseSystemShape)
			}
			if state.ShapeFamily != "" {
				options.ShapeFamily = pointer.ToEnum[dbversions.ShapeFamilyType](state.ShapeFamily)
			}
			if state.StorageManagement != "" {
				options.StorageManagement = pointer.ToEnum[dbversions.StorageManagementType](state.StorageManagement)
			}

			resp, err := client.ListByLocation(ctx, id, options)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return fmt.Errorf("%s was not found", id)
				}
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			state.Versions = make([]DatabaseVersionItemModel, 0)

			if model := resp.Model; model != nil {
				for _, element := range *model {
					if props := element.Properties; props != nil {
						item := DatabaseVersionItemModel{
							Name:                       pointer.From(element.Name),
							Version:                    props.Version,
							LatestVersion:              pointer.From(props.IsLatestForMajorVersion),
							PluggableDatabaseSupported: pointer.From(props.SupportsPdb),
						}
						state.Versions = append(state.Versions, item)
					}
				}
			}
			metadata.SetID(id)

			return metadata.Encode(&state)
		},
	}
}
