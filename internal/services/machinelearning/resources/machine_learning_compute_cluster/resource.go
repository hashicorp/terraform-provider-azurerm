// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package machine_learning_compute_cluster

import (
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/machinelearningservices/2025-06-01/machinelearningcomputes"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func RegisterResource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Manages a Machine Learning Compute Cluster.",
		Create:      resourceComputeClusterCreate,
		Read:        resourceComputeClusterRead,
		Update:      resourceComputeClusterUpdate,
		Delete:      resourceComputeClusterDelete,

		Importer: pluginsdk.ImporterValidatingResourceId(func(id string) error {
			_, err := machinelearningcomputes.ParseComputeID(id)
			return err
		}),

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(machineLearningComputeClusterSchema),
	}
}
