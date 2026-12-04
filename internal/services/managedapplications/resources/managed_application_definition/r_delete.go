// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package managed_application_definition

import (
	"fmt"

	"github.com/hashicorp/go-azure-sdk/resource-manager/managedapplications/2021-07-01/applicationdefinitions"
	managedapplicationsclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/managedapplications/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceManagedApplicationDefinitionDelete(d *pluginsdk.ResourceData, meta any) error {
	client := managedapplicationsclient.From(meta).ApplicationDefinitionClient
	ctx, cancel := timeouts.ForDelete(meta, d)
	defer cancel()

	id, err := applicationdefinitions.ParseApplicationDefinitionID(d.Id())
	if err != nil {
		return err
	}

	if _, err = client.Delete(ctx, *id); err != nil {
		return fmt.Errorf("issuing AzureRM delete request for '%s': %+v", *id, err)
	}

	return nil
}
