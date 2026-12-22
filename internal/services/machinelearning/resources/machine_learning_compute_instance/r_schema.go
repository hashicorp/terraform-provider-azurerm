// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package machine_learning_compute_instance

import (
	"regexp"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/machinelearningservices/2025-06-01/machinelearningcomputes"
	"github.com/hashicorp/go-azure-sdk/resource-manager/machinelearningservices/2025-06-01/workspaces"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/suppress"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func machineLearningComputeInstanceSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name which should be used for this Machine Learning Compute Instance.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
			ValidateFunc: validation.StringMatch(
				regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9-]{3,24}$`),
				"It can include letters, digits and dashes. It must start with a letter, end with a letter or digit, and be between 3 and 24 characters in length.",
			),
		},

		"machine_learning_workspace_id": {
			Description:  "The ID of the Machine Learning Workspace.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: workspaces.ValidateWorkspaceID,
		},

		"virtual_machine_size": {
			Description:      "The Virtual Machine Size.",
			Type:             pluginsdk.TypeString,
			Required:         true,
			ForceNew:         true,
			DiffSuppressFunc: suppress.CaseDifference,
		},

		"authorization_type": {
			Description:  "The Compute Instance Authorization type.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringInSlice(machinelearningcomputes.PossibleValuesForComputeInstanceAuthorizationType(), false),
		},

		"assign_to_user": {
			Description: "A user explicitly assigned to a personal compute instance.",
			Type:        pluginsdk.TypeList,
			Optional:    true,
			ForceNew:    true,
			MaxItems:    1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"tenant_id": {
						Description:  "User's AAD Tenant ID.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.IsUUID,
					},

					"object_id": {
						Description:  "User's AAD Object ID.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
				},
			},
		},

		"description": {
			Description: "The description of the Machine Learning Compute Instance.",
			Type:        pluginsdk.TypeString,
			Optional:    true,
			ForceNew:    true,
		},

		"identity": commonschema.SystemAssignedUserAssignedIdentityOptionalForceNew(),

		"local_auth_enabled": {
			Description: "Whether local authentication methods are enabled.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
			Default:     true,
		},

		"ssh": {
			Description: "The policy and settings for SSH access.",
			Type:        pluginsdk.TypeList,
			Optional:    true,
			ForceNew:    true,
			MaxItems:    1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"public_key": {
						Description: "The SSH RSA public key file as a string. Use \"ssh-keygen -t rsa -b 2048\" to generate your SSH key pairs.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"username": {
						Description: "The admin username of this Machine Learning Compute Instance.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"port": {
						Description: "Describes the port for connecting through SSH.",
						Type:        pluginsdk.TypeInt,
						Computed:    true,
					},
				},
			},
		},

		"subnet_resource_id": {
			Description:  "Virtual Network subnet resource ID the compute nodes belong to.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: commonids.ValidateSubnetID,
		},

		"node_public_ip_enabled": {
			Description: "Whether the compute instance will have a public IP.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			ForceNew:    true,
			Default:     true,
		},

		"tags": commonschema.TagsForceNew(),
	}
}
