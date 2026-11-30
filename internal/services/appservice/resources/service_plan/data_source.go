// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package service_plan

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	appserviceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/appservice/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/appservice/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/appservice/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

type ServicePlanDataSourceModel struct {
	Name                        string            `tfschema:"name"`
	ResourceGroup               string            `tfschema:"resource_group_name"`
	Location                    string            `tfschema:"location"`
	Kind                        string            `tfschema:"kind"`
	OSType                      OSType            `tfschema:"os_type"`
	Sku                         string            `tfschema:"sku_name"`
	AppServiceEnvironmentId     string            `tfschema:"app_service_environment_id"`
	PerSiteScaling              bool              `tfschema:"per_site_scaling_enabled"`
	PremiumPlanAutoScaleEnabled bool              `tfschema:"premium_plan_auto_scale_enabled"`
	Reserved                    bool              `tfschema:"reserved"`
	WorkerCount                 int64             `tfschema:"worker_count"`
	MaximumElasticWorkerCount   int64             `tfschema:"maximum_elastic_worker_count"`
	ZoneBalancing               bool              `tfschema:"zone_balancing_enabled"`
	Tags                        map[string]string `tfschema:"tags"`
}

func (r DataSource) ModelObject() any {
	return &ServicePlanDataSourceModel{}
}

func (r DataSource) ResourceType() string {
	return "azurerm_service_plan"
}

func (r DataSource) Description() string {
	return "Use this data source to access information about an existing Service Plan."
}

func (r DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of this Service Plan.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validate.ServicePlanName,
		},

		"resource_group_name": commonschema.ResourceGroupNameForDataSource(),
	}
}

func (r DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"location": commonschema.LocationComputed(),

		"sku_name": {
			Description: "The SKU for the Service Plan.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"app_service_environment_id": {
			Description: "The ID of the App Service Environment this Service Plan is part of.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"os_type": {
			Description: "The O/S type for the App Services hosted in this plan.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"per_site_scaling_enabled": {
			Description: "Whether per site scaling is enabled.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},

		"premium_plan_auto_scale_enabled": {
			Description: "Whether premium plan autoscale is enabled.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},

		"worker_count": {
			Description: "The number of Workers (instances) allocated.",
			Type:        pluginsdk.TypeInt,
			Computed:    true,
		},

		"maximum_elastic_worker_count": {
			Description: "The maximum number of workers in use in an Elastic SKU Plan.",
			Type:        pluginsdk.TypeInt,
			Computed:    true,
		},

		"kind": {
			Description: "A string representing the Kind of Service Plan.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"reserved": {
			Description: "Whether this is a reserved Service Plan Type. `true` if `os_type` is `Linux`, otherwise `false`.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},

		"zone_balancing_enabled": {
			Description: "Whether the Service Plan balances across Availability Zones in the region.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},

		"tags": commonschema.TagsDataSource(),
	}
}

func (r DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := appserviceclient.From(metadata.Client).ServicePlanClient
			subscriptionId := account.From(metadata.Client).SubscriptionId

			var servicePlan ServicePlanDataSourceModel
			if err := metadata.Decode(&servicePlan); err != nil {
				return err
			}

			id := commonids.NewAppServicePlanID(subscriptionId, servicePlan.ResourceGroup, servicePlan.Name)

			existing, err := client.Get(ctx, id)
			if err != nil {
				if response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("%s not found", id)
				}
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			if model := existing.Model; model != nil {
				servicePlan.Location = location.Normalize(model.Location)
				servicePlan.Kind = pointer.From(model.Kind)

				if sku := model.Sku; sku != nil {
					if sku.Name != nil {
						servicePlan.Sku = *sku.Name
						if sku.Capacity != nil {
							servicePlan.WorkerCount = *sku.Capacity
						}
					}
				}

				if props := model.Properties; props != nil {
					servicePlan.OSType = OSTypeWindows
					if props.HyperV != nil && *props.HyperV {
						servicePlan.OSType = OSTypeWindowsContainer
					}
					if props.Reserved != nil && *props.Reserved {
						servicePlan.OSType = OSTypeLinux
					}

					if props.HostingEnvironmentProfile != nil && props.HostingEnvironmentProfile.Id != nil {
						servicePlan.AppServiceEnvironmentId = pointer.From(props.HostingEnvironmentProfile.Id)
					}

					if pointer.From(props.ElasticScaleEnabled) && servicePlan.Sku != "" && helpers.PlanIsPremium(servicePlan.Sku) {
						servicePlan.PremiumPlanAutoScaleEnabled = pointer.From(props.ElasticScaleEnabled)
					}

					servicePlan.PerSiteScaling = pointer.From(props.PerSiteScaling)
					servicePlan.Reserved = pointer.From(props.Reserved)
					servicePlan.ZoneBalancing = pointer.From(props.ZoneRedundant)
					servicePlan.MaximumElasticWorkerCount = pointer.From(props.MaximumElasticWorkerCount)
				}
				servicePlan.Tags = pointer.From(model.Tags)
			}

			metadata.SetID(id)

			return metadata.Encode(&servicePlan)
		},
	}
}
