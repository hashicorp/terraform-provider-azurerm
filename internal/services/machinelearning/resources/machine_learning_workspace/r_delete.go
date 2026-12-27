// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package machine_learning_workspace

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/machinelearningservices/2025-06-01/workspaces"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	machinelearningclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/machinelearning/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceMachineLearningWorkspaceDelete(d *pluginsdk.ResourceData, meta any) error {
	client := machinelearningclient.From(meta).Workspaces
	ctx, cancel := timeouts.ForDelete(meta, d)
	defer cancel()

	id, err := workspaces.ParseWorkspaceID(d.Id())
	if err != nil {
		return err
	}

	options := workspaces.DefaultDeleteOperationOptions()
	if features.From(meta).MachineLearning.PurgeSoftDeletedWorkspaceOnDestroy {
		options = workspaces.DeleteOperationOptions{
			ForceToPurge: pointer.To(true),
		}
	}

	if err := client.DeleteThenPoll(ctx, *id, options); err != nil {
		return fmt.Errorf("deleting %s: %+v", *id, err)
	}

	return nil
}
