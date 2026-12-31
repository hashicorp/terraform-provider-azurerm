// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cdn_frontdoor_edge_action_default_version

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/edgeactionversions"
	"github.com/hashicorp/go-azure-sdk/sdk/client/pollers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/cdn/custompollers"
)

// findDefaultVersion returns the ID of the version which is the default version of the Edge Action, or nil if no
// version is the default (e.g. the Edge Action has no versions)
func findDefaultVersion(ctx context.Context, client *edgeactionversions.EdgeActionVersionsClient, id edgeactionversions.EdgeActionId) (*edgeactionversions.VersionId, error) {
	resp, err := client.ListByEdgeActionComplete(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("listing versions of %s: %+v", id, err)
	}

	for _, item := range resp.Items {
		if item.Properties == nil || item.Properties.IsDefaultVersion != edgeactionversions.EdgeActionIsDefaultVersionTrue || item.Id == nil {
			continue
		}

		versionId, err := edgeactionversions.ParseVersionIDInsensitively(*item.Id)
		if err != nil {
			return nil, err
		}

		return versionId, nil
	}

	return nil, nil
}

// findOriginalVersion returns the ID of the recorded original default version, or nil if none was recorded or the
// version no longer exists
func findOriginalVersion(ctx context.Context, client *edgeactionversions.EdgeActionVersionsClient, input string) (*edgeactionversions.VersionId, error) {
	if input == "" {
		return nil, nil
	}

	id, err := edgeactionversions.ParseVersionID(input)
	if err != nil {
		return nil, err
	}

	resp, err := client.Get(ctx, *id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return nil, nil
		}
		return nil, fmt.Errorf("retrieving %s: %+v", id, err)
	}

	return id, nil
}

// setDefaultVersion makes the given version the default version of its Edge Action, unless it already is
func setDefaultVersion(ctx context.Context, client *edgeactionversions.EdgeActionVersionsClient, edgeActionId edgeactionversions.EdgeActionId, versionId edgeactionversions.VersionId) error {
	current, err := findDefaultVersion(ctx, client, edgeActionId)
	if err != nil {
		return err
	}

	// calling `swapDefault` on the version which is already the default is rejected by the API
	if current == nil || current.VersionName != versionId.VersionName {
		if err := client.SwapDefaultThenPoll(ctx, versionId); err != nil {
			return fmt.Errorf("making %s the default version: %+v", versionId, err)
		}
	}

	// the swap continues after the `swapDefault` operation has completed, so wait until the version is the default. This
	// also applies when the version already was the default, since an earlier swap could still be in progress
	pollerType := custompollers.NewFrontDoorEdgeActionDefaultVersionPoller(client, versionId)
	poller := pollers.NewPoller(pollerType, 30*time.Second, pollers.DefaultNumberOfDroppedConnectionsToAllow)
	if err := poller.PollUntilDone(ctx); err != nil {
		return fmt.Errorf("waiting for %s to become the default version: %+v", versionId, err)
	}

	return nil
}
