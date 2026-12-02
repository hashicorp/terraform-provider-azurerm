// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package nginx_configuration

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/nginx/2025-11-01/nginxconfigurationresponses"
	"github.com/hashicorp/go-azure-sdk/resource-manager/nginx/2025-11-01/nginxdeployments"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	nginxclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/nginx/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type ProtectedFileData struct {
	VirtualPath string `tfschema:"virtual_path"`
	ContentHash string `tfschema:"content_hash"`
}

type ConfigurationDataSourceModel struct {
	NginxDeploymentId string              `tfschema:"nginx_deployment_id"`
	ConfigFile        []ConfigFile        `tfschema:"config_file"`
	ProtectedFile     []ProtectedFileData `tfschema:"protected_file"`
	PackageData       string              `tfschema:"package_data"`
	RootFile          string              `tfschema:"root_file"`
}

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

func (m DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"nginx_deployment_id": {
			Description:  "The ID of the Nginx Deployment.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: nginxdeployments.ValidateNginxDeploymentID,
		},
	}
}

func (m DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"config_file": {
			Type:     pluginsdk.TypeSet,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"content": {
						Description: "The base-64 encoded contents of this configuration file.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"virtual_path": {
						Description: "The path of this configuration file.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"protected_file": {
			Type:     pluginsdk.TypeSet,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"content_hash": {
						Description: "The hash of the contents of this configuration file prefixed by the algorithm used.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"virtual_path": {
						Description: "The path of this configuration file.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"package_data": {
			Description: "The package data for this configuration.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"root_file": {
			Description: "The root file path of this Nginx Configuration.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}

func (m DataSource) ModelObject() any {
	return &ConfigurationDataSourceModel{}
}

func (m DataSource) ResourceType() string {
	return "azurerm_nginx_configuration"
}

func (m DataSource) Description() string {
	return "Use this data source to access information about an existing Nginx Configuration."
}

func (m DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := nginxclient.From(metadata.Client).NginxConfigurationResponses
			var model ConfigurationDataSourceModel
			if err := metadata.Decode(&model); err != nil {
				return err
			}
			deploymentId, err := nginxdeployments.ParseNginxDeploymentID(model.NginxDeploymentId)
			if err != nil {
				return err
			}
			id := nginxconfigurationresponses.NewConfigurationID(
				deploymentId.SubscriptionId,
				deploymentId.ResourceGroupName,
				deploymentId.NginxDeploymentName,
				defaultConfigurationName,
			)
			result, err := client.ConfigurationsGet(ctx, id)
			if err != nil {
				if response.WasNotFound(result.HttpResponse) {
					return fmt.Errorf("%s was not found", id)
				}
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			output := ConfigurationDataSourceModel{
				NginxDeploymentId: deploymentId.ID(),
			}

			if model := result.Model; model != nil {
				prop := result.Model.Properties
				output.RootFile = pointer.From(prop.RootFile)

				if prop.Package != nil && prop.Package.Data != nil {
					output.PackageData = pointer.From(prop.Package.Data)
				}

				if files := prop.Files; files != nil {
					for _, file := range *files {
						output.ConfigFile = append(output.ConfigFile, ConfigFile{
							Content:     pointer.From(file.Content),
							VirtualPath: pointer.From(file.VirtualPath),
						})
					}
				}

				if files := prop.ProtectedFiles; files != nil {
					for _, file := range *files {
						output.ProtectedFile = append(output.ProtectedFile, ProtectedFileData{
							VirtualPath: pointer.From(file.VirtualPath),
							ContentHash: pointer.From(file.ContentHash),
						})
					}
				}
			}

			metadata.SetID(id)
			return metadata.Encode(&output)
		},
	}
}
