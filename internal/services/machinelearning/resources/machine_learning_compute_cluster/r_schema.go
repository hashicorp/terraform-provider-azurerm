// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package machine_learning_compute_cluster

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/machinelearningservices/2025-06-01/machinelearningcomputes"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/machinelearning/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func machineLearningComputeClusterSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name which should be used for this Machine Learning Compute Cluster.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validate.ComputeClusterName,
		},

		"machine_learning_workspace_id": {
			Description: "The ID of the Machine Learning Workspace.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
		},

		"location": commonschema.Location(),

		"vm_size": {
			Description: "The size of the VM.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
		},

		"vm_priority": {
			Description:  "The priority of the VM.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringInSlice(machinelearningcomputes.PossibleValuesForVMPriority(), false),
		},

		"identity": commonschema.SystemAssignedUserAssignedIdentityOptional(),

		"scale_settings": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"max_node_count": {
						Description: "Maximum node count.",
						Type:        pluginsdk.TypeInt,
						Required:    true,
					},
					"min_node_count": {
						Description: "Minimal node count.",
						Type:        pluginsdk.TypeInt,
						Required:    true,
					},
					"scale_down_nodes_after_idle_duration": {
						Description: "Node Idle Time Before Scale Down: defines the time until the compute is shut down when it has gone into Idle state. It is defined according to W3C XML schema standard for duration.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},
				},
			},
		},

		"local_auth_enabled": {
			Description: "Whether local authentication methods are enabled.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
			Default:     true,
		},

		"node_public_ip_enabled": {
			Description: "Whether the compute cluster will have a public IP.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
			Default:     true,
		},

		"ssh": {
			Description: "Credentials for an administrator user account that will be created on each compute node.",
			Type:        pluginsdk.TypeList,
			Optional:    true,
			ForceNew:    true,
			MaxItems:    1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"admin_username": {
						Description: "Name of the administrator user account which can be used to SSH to nodes.",
						Type:        pluginsdk.TypeString,
						Required:    true,
						ForceNew:    true,
					},
					"admin_password": {
						Description:  "Password of the administrator user account.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ForceNew:     true,
						Sensitive:    true,
						AtLeastOneOf: []string{"ssh.0.admin_password", "ssh.0.key_value"},
					},
					"key_value": {
						Description:  "SSH public key of the administrator user account.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ForceNew:     true,
						AtLeastOneOf: []string{"ssh.0.admin_password", "ssh.0.key_value"},
					},
				},
			},
		},

		"description": {
			Description: "The description of the Machine Learning compute.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			ForceNew:    true,
		},

		"ssh_public_access_enabled": {
			Description: "Whether to enable the public SSH port.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
			Default:     false,
		},

		"subnet_resource_id": {
			Description: "The ID of the Subnet that the Compute Cluster should reside in.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			// NOTE: O+C as you don't have to specify it for Azure to assign one to the cluster
			Computed: true,
			ForceNew: true,
		},

		"tags": commonschema.Tags(),
	}
}
