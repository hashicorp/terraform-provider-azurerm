// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package custompollers

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/edgeactionversions"
	"github.com/hashicorp/go-azure-sdk/sdk/client/pollers"
)

var _ pollers.PollerType = &frontDoorEdgeActionDefaultVersionPoller{}

// frontDoorEdgeActionDefaultVersionPoller waits for an Edge Action Version to become the default version, since
// the swap continues in the background (with the version `Upgrading`) after the `swapDefault` operation has completed
type frontDoorEdgeActionDefaultVersionPoller struct {
	client *edgeactionversions.EdgeActionVersionsClient
	id     edgeactionversions.VersionId
}

func NewFrontDoorEdgeActionDefaultVersionPoller(client *edgeactionversions.EdgeActionVersionsClient, id edgeactionversions.VersionId) pollers.PollerType {
	return &frontDoorEdgeActionDefaultVersionPoller{
		client: client,
		id:     id,
	}
}

func (p frontDoorEdgeActionDefaultVersionPoller) Poll(ctx context.Context) (*pollers.PollResult, error) {
	resp, err := p.client.Get(ctx, p.id)
	if err != nil {
		return nil, fmt.Errorf("retrieving %s: %+v", p.id, err)
	}

	if resp.Model == nil || resp.Model.Properties == nil {
		return nil, fmt.Errorf("retrieving %s: `properties` was nil", p.id)
	}

	props := resp.Model.Properties
	switch state := pointer.From(props.ProvisioningState); state {
	case edgeactionversions.ProvisioningStateFailed, edgeactionversions.ProvisioningStateCanceled:
		return nil, fmt.Errorf("%s finished provisioning with state %q while becoming the default version", p.id, string(state))
	case edgeactionversions.ProvisioningStateSucceeded:
		if props.IsDefaultVersion == edgeactionversions.EdgeActionIsDefaultVersionTrue {
			return &pollers.PollResult{
				PollInterval: 30 * time.Second,
				Status:       pollers.PollingStatusSucceeded,
			}, nil
		}
	}

	return &pollers.PollResult{
		PollInterval: 30 * time.Second,
		Status:       pollers.PollingStatusInProgress,
	}, nil
}
