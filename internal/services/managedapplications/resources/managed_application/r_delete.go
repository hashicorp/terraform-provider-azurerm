// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package managed_application

import (
	"fmt"

	"github.com/hashicorp/go-azure-sdk/resource-manager/managedapplications/2021-07-01/applications"
	managedapplicationsclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/managedapplications/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceManagedApplicationDelete(d *pluginsdk.ResourceData, meta any) error {
	client := managedapplicationsclient.From(meta).ApplicationClient
	ctx, cancel := timeouts.ForDelete(meta, d)
	defer cancel()

	id, err := applications.ParseApplicationID(d.Id())
	if err != nil {
		return err
	}

	if err = client.DeleteThenPoll(ctx, *id); err != nil {
		return fmt.Errorf("failed to delete %s: %+v", *id, err)
	}

	return nil
}
