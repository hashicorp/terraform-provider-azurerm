// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package managed_disk_sas_token

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/compute/2023-04-02/disks"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	computeclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/compute/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceManagedDiskSasTokenCreate(d *pluginsdk.ResourceData, meta any) error { // azignore:AZR024 - grants access to the disk, and the create errors when access is already granted
	client := computeclient.From(meta).DisksClient
	ctx, cancel := timeouts.ForCreate(meta, d)
	defer cancel()

	durationInSeconds := int64(d.Get("duration_in_seconds").(int))
	access := disks.AccessLevel(d.Get("access_level").(string))

	diskId, err := commonids.ParseManagedDiskID(d.Get("managed_disk_id").(string))
	if err != nil {
		return err
	}

	grantAccessData := disks.GrantAccessData{
		Access:            access,
		DurationInSeconds: durationInSeconds,
	}

	resp, err := client.Get(ctx, *diskId)
	if err != nil {
		return fmt.Errorf("retrieving Disk %s: %+v", *diskId, err)
	}

	if resp.Model == nil {
		return fmt.Errorf("retrieving %s: `model` was nil", *diskId)
	}
	if resp.Model.Properties == nil {
		return fmt.Errorf("retrieving %s: `model.Properties` was nil", *diskId)
	}
	props := *resp.Model.Properties

	// checking whether disk export SAS URL is active already before creating. If yes, we raise an error
	if *props.DiskState == disks.DiskStateActiveSAS {
		return fmt.Errorf("active SAS Token for Disk Export already exists, cannot create another one %s", *diskId)
	}

	future, err := client.GrantAccess(ctx, *diskId, grantAccessData) // azignore:AZR017 - the SAS URL is in the wait's last response, which the ThenPoll form drops
	if err != nil {
		return fmt.Errorf("granting access to %s: %+v", *diskId, err)
	}

	// Normally we would use `CallbackThenPoll` but we need the last response for the SAS access URL
	if !features.From(meta).PersistIDOnCreateBeforePollingForCompletion {
		d.SetId(diskId.ID())
	}

	if err := future.Poller.PollUntilDone(ctx); err != nil {
		return fmt.Errorf("waiting for access to be granted to %s: %+v", *diskId, err)
	}

	d.SetId(diskId.ID())

	lastResponse := future.Poller.LatestResponse()
	if lastResponse == nil {
		return fmt.Errorf("waiting for access to be granted to %s: last response was nil", *diskId)
	}

	var result Result
	if err := lastResponse.Unmarshal(&result); err != nil {
		return fmt.Errorf("retrieving SAS Token for Disk Access %s: %+v", *diskId, err)
	}

	d.Set("sas_url", result.Properties.Output.AccessSAS)

	return resourceManagedDiskSasTokenRead(d, meta)
}
