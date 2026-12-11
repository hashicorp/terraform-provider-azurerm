// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package hdinsight_interactive_query_cluster

import (
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/hdinsight/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages an HDInsight Interactive Query Cluster.",
		Create:      resourceHDInsightInteractiveQueryClusterCreate,
		Read:        resourceHDInsightInteractiveQueryClusterRead,
		Update:      helpers.HdinsightClusterUpdate("Interactive Query", resourceHDInsightInteractiveQueryClusterRead),
		Delete:      helpers.HdinsightClusterDelete("Interactive Query"),

		Importer: pluginsdk.ImporterValidatingResourceId(func(id string) error {
			_, err := commonids.ParseHDInsightClusterID(id)
			return err
		}),

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(60 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(60 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(60 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(hdinsightInteractiveQueryClusterSchema),
	}
}
