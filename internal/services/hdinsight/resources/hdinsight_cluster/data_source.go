// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package hdinsight_cluster

import (
	"fmt"
	"maps"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/hdinsight/2021-06-01/configurations"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	hdinsightclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/hdinsight/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/hdinsight/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/hdinsight/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing HDInsight Cluster.",
		Read:        dataSourceHDInsightClusterRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of this HDInsight Cluster.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.HDInsightName,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"cluster_version": {
					Description: "The version of HDInsights which is used on this HDInsight Cluster.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"component_versions": {
					Description: "A map of versions of software used on this HDInsights Cluster.",
					Type:        pluginsdk.TypeMap,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"kind": {
					Description: "The kind of HDInsight Cluster this is, such as a Spark or Storm cluster.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"tier": {
					Description: "The SKU / Tier of this HDInsight Cluster.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"tls_min_version": {
					Description: "The minimal supported TLS version.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"gateway": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"enabled": {
								Description: "Whether the Ambari Portal is enabled.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},
							"username": {
								Description: "The username used for the Ambari Portal.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"password": {
								Description: "The password used for the Ambari Portal.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
								Sensitive:   true,
							},
						},
					},
				},

				"tags": commonschema.TagsDataSource(),

				"edge_ssh_endpoint": {
					Description: "The SSH Endpoint of the Edge Node for this HDInsight Cluster, if an Edge Node exists.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"https_endpoint": {
					Description: "The HTTPS Endpoint for this HDInsight Cluster.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"kafka_rest_proxy_endpoint": {
					Description: "The Kafka Rest Proxy Endpoint for this HDInsight Cluster.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"ssh_endpoint": {
					Description: "The SSH Endpoint for this HDInsight Cluster.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
				"cluster_id": {
					Description: "The HDInsight Cluster ID.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
			}
		}),
	}
}

func dataSourceHDInsightClusterRead(d *pluginsdk.ResourceData, meta any) error {
	clustersClient := hdinsightclient.From(meta).Clusters
	subscriptionId := account.From(meta).SubscriptionId
	configurationsClient := hdinsightclient.From(meta).Configurations
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := commonids.NewHDInsightClusterID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))
	resp, err := clustersClient.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	configurationId := configurations.NewConfigurationID(id.SubscriptionId, id.ResourceGroupName, id.ClusterName, "gateway")
	configurationResp, err := configurationsClient.Get(ctx, configurationId)
	if err != nil {
		return fmt.Errorf("retrieving Configuration for %s: %+v", id, err)
	}

	configuration := make(map[string]string)
	if model := configurationResp.Model; model != nil {
		configuration = *model
	}

	d.SetId(id.ID())

	d.Set("name", id.ClusterName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.Normalize(model.Location))

		if props := model.Properties; props != nil {
			d.Set("cluster_id", props.ClusterId)
			d.Set("cluster_version", props.ClusterVersion)
			d.Set("tier", pointer.FromEnum(props.Tier))
			d.Set("tls_min_version", props.MinSupportedTlsVersion)

			d.Set("component_versions", flattenHDInsightsDataSourceComponentVersions(props.ClusterDefinition.ComponentVersion))
			d.Set("kind", pointer.FromEnum(props.ClusterDefinition.Kind))
			if err := d.Set("gateway", helpers.FlattenHDInsightsConfigurations(configuration, d)); err != nil {
				return fmt.Errorf("flattening `gateway`: %+v", err)
			}

			d.Set("edge_ssh_endpoint", helpers.FindHDInsightConnectivityEndpoint("EDGESSH", props.ConnectivityEndpoints))
			d.Set("https_endpoint", helpers.FindHDInsightConnectivityEndpoint("HTTPS", props.ConnectivityEndpoints))
			d.Set("ssh_endpoint", helpers.FindHDInsightConnectivityEndpoint("SSH", props.ConnectivityEndpoints))
			d.Set("kafka_rest_proxy_endpoint", helpers.FindHDInsightConnectivityEndpoint("KafkaRestProxyPublicEndpoint", props.ConnectivityEndpoints))
		}

		if err := tags.FlattenAndSet(d, model.Tags); err != nil {
			return err
		}
	}

	return nil
}

func flattenHDInsightsDataSourceComponentVersions(input *map[string]string) map[string]string {
	output := make(map[string]string)

	if input != nil {
		maps.Copy(output, *input)
	}

	return output
}
