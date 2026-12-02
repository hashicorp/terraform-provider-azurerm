// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package elastic_cloud_elasticsearch

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/elastic/2023-06-01/monitorsresource"
	"github.com/hashicorp/go-azure-sdk/resource-manager/elastic/2023-06-01/rules"
	"github.com/hashicorp/go-azure-sdk/resource-manager/elastic/2025-06-01/elasticmonitorresources"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	elasticclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/elastic/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/elastic/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Elasticsearch resource.",
		Read:        dataSourceElasticsearchRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		Schema: map[string]*pluginsdk.Schema{
			// Required
			"name": {
				Description:  "The name of the Elasticsearch resource.",
				Type:         pluginsdk.TypeString,
				Required:     true,
				ValidateFunc: validate.ElasticName,
			},

			"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

			// Computed
			"location": commonschema.LocationComputed(),

			"sku_name": {
				Description: "The name of the SKU used for this Elasticsearch.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"elastic_cloud_email_address": {
				Description: "The Email Address which is associated with this Elasticsearch account.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},

			"monitoring_enabled": {
				Description: "Whether monitoring is enabled on this Elasticsearch.",
				Type:        pluginsdk.TypeBool,
				Computed:    true,
			},

			"logs": {
				Type:     pluginsdk.TypeList,
				Optional: true,
				Computed: true, // azignore:AZS007 - pre-existing violation
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"filtering_tag": {
							Type:     pluginsdk.TypeList,
							Computed: true,
							Elem: &pluginsdk.Resource{
								Schema: map[string]*pluginsdk.Schema{
									"name": {
										Description: "The name (key) of the Tag which should be filtered.",
										Type:        pluginsdk.TypeString,
										Computed:    true,
									},
									"value": {
										Description: "The value of the Tag which should be filtered.",
										Type:        pluginsdk.TypeString,
										Computed:    true,
									},
									"action": {
										Description: "The type of action which is taken when the Tag matches the `name` and `value`.",
										Type:        pluginsdk.TypeString,
										Computed:    true,
									},
								},
							},
						},

						"send_azuread_logs": {
							Description: "Whether the AzureAD Logs are sent to the Elasticsearch cluster.",
							Type:        pluginsdk.TypeBool,
							Computed:    true,
						},

						"send_activity_logs": {
							Description: "Whether the Azure Activity Logs are sent to the Elasticsearch cluster.",
							Type:        pluginsdk.TypeBool,
							Computed:    true,
						},

						"send_subscription_logs": {
							Description: "Whether the Azure Subscription Logs are sent to the Elasticsearch cluster.",
							Type:        pluginsdk.TypeBool,
							Computed:    true,
						},
					},
				},
			},

			"tags": commonschema.TagsDataSource(),

			"elastic_cloud_deployment_id": {
				Description: "The ID of the Deployment within Elastic Cloud.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},
			"elastic_cloud_sso_default_url": {
				Type:     pluginsdk.TypeString,
				Computed: true,
			},
			"elastic_cloud_user_id": {
				Description: "The ID of the User Account within Elastic Cloud.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},
			"elasticsearch_service_url": {
				Description: "The URL to the Elasticsearch Service associated with this Elasticsearch.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},
			"kibana_service_url": {
				Description: "The URL to the Kibana Dashboard associated with this Elasticsearch.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},
			"kibana_sso_uri": {
				Description: "The URI used for SSO to the Kibana Dashboard associated with this Elasticsearch.",
				Type:        pluginsdk.TypeString,
				Computed:    true,
			},
		},
	}
}

func dataSourceElasticsearchRead(d *schema.ResourceData, meta any) error {
	client := elasticclient.From(meta).MonitorClient
	hostingTypeClient := elasticclient.From(meta).ServerlessMonitorClient
	logsClient := elasticclient.From(meta).TagRuleClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := monitorsresource.NewMonitorID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))
	resp, err := client.MonitorsGet(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	hostingTypeId := elasticmonitorresources.NewMonitorID(id.SubscriptionId, id.ResourceGroupName, id.MonitorName)
	hostingTypeResp, err := hostingTypeClient.MonitorsGet(ctx, hostingTypeId)
	if err != nil {
		return fmt.Errorf("retrieving %s: %+v", hostingTypeId, err)
	}
	if err := validateElasticCloudHostedMonitor(&hostingTypeId, hostingTypeResp.Model); err != nil {
		return err
	}

	tagRuleId := rules.NewTagRuleID(id.SubscriptionId, id.ResourceGroupName, id.MonitorName, "default")
	rulesResp, err := logsClient.TagRulesGet(ctx, tagRuleId)
	if err != nil {
		if !response.WasNotFound(rulesResp.HttpResponse) {
			return fmt.Errorf("retrieving logs for %s: %+v", id, err)
		}
	}

	d.Set("name", id.MonitorName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.Normalize(model.Location))

		if props := model.Properties; props != nil {
			monitoringEnabled := false
			if props.MonitoringStatus != nil {
				monitoringEnabled = *props.MonitoringStatus == monitorsresource.MonitoringStatusEnabled
			}
			d.Set("monitoring_enabled", monitoringEnabled)

			if elastic := props.ElasticProperties; elastic != nil {
				if elastic.ElasticCloudDeployment != nil {
					// AzureSubscriptionId is the same as the subscription deployed into, so no point exposing it
					// ElasticsearchRegion is `{Cloud}-{Region}` - so the same as location/not worth exposing for now?
					d.Set("elastic_cloud_deployment_id", elastic.ElasticCloudDeployment.DeploymentId)
					d.Set("elasticsearch_service_url", elastic.ElasticCloudDeployment.ElasticsearchServiceURL)
					d.Set("kibana_service_url", elastic.ElasticCloudDeployment.KibanaServiceURL)
					d.Set("kibana_sso_uri", elastic.ElasticCloudDeployment.KibanaSsoURL)
				}
				if elastic.ElasticCloudUser != nil {
					d.Set("elastic_cloud_user_id", elastic.ElasticCloudUser.Id)
					d.Set("elastic_cloud_email_address", elastic.ElasticCloudUser.EmailAddress)
					d.Set("elastic_cloud_sso_default_url", elastic.ElasticCloudUser.ElasticCloudSsoDefaultURL)
				}
			}
		}

		skuName := ""
		if model.Sku != nil {
			skuName = model.Sku.Name
		}
		d.Set("sku_name", skuName)

		if err := tags.FlattenAndSet(d, model.Tags); err != nil {
			return err
		}
	}

	if err := d.Set("logs", flattenTagRule(rulesResp.Model)); err != nil {
		return fmt.Errorf("setting `logs`: %+v", err)
	}

	d.SetId(id.ID())

	return nil
}
