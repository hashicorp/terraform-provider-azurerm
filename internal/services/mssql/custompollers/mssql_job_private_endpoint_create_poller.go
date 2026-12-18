// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package custompollers

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/sql/2025-01-01/jobprivateendpoints"
	"github.com/hashicorp/go-azure-sdk/sdk/client"
	"github.com/hashicorp/go-azure-sdk/sdk/client/pollers"
)

var _ pollers.PollerType = &MssqlJobPrivateEndpointCreatePoller{}

// The LRO stucks in `InProgress` until the private endpoint connection is manually approved.
// Tracked by https://github.com/Azure/azure-rest-api-specs/issues/48803
type MssqlJobPrivateEndpointCreatePoller struct {
	client            *jobprivateendpoints.JobPrivateEndpointsClient
	id                jobprivateendpoints.PrivateEndpointId
	asyncOperationURL *url.URL
}

func NewMssqlJobPrivateEndpointCreatePoller(
	jobPrivateEndpointsClient *jobprivateendpoints.JobPrivateEndpointsClient,
	id jobprivateendpoints.PrivateEndpointId,
	asyncOperationURL string,
) *MssqlJobPrivateEndpointCreatePoller {
	var parsedURL *url.URL
	if asyncOperationURL != "" {
		if u, err := url.Parse(asyncOperationURL); err == nil && u.IsAbs() {
			parsedURL = u
		}
	}

	return &MssqlJobPrivateEndpointCreatePoller{
		client:            jobPrivateEndpointsClient,
		id:                id,
		asyncOperationURL: parsedURL,
	}
}

func (p *MssqlJobPrivateEndpointCreatePoller) Poll(ctx context.Context) (*pollers.PollResult, error) {
	if p.asyncOperationURL != nil {
		result, done, err := p.pollAsyncOperation(ctx)
		if err != nil || done {
			return result, err
		}
	}

	resp, err := p.client.Get(ctx, p.id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return &pollingInProgress, nil
		}

		return &pollingFailed, fmt.Errorf("retrieving %s: %+v", p.id, err)
	}

	if resp.Model != nil && resp.Model.Properties != nil && pointer.From(resp.Model.Properties.PrivateEndpointId) != "" {
		return &pollingSuccess, nil
	}

	return &pollingInProgress, nil
}

func (p *MssqlJobPrivateEndpointCreatePoller) pollAsyncOperation(ctx context.Context) (*pollers.PollResult, bool, error) {
	opts := client.RequestOptions{
		ContentType: "application/json; charset=utf-8",
		ExpectedStatusCodes: []int{
			http.StatusOK,
			http.StatusAccepted,
		},
		HttpMethod: http.MethodGet,
		Path:       p.asyncOperationURL.Path,
	}

	req, err := p.client.Client.NewRequest(ctx, opts)
	if err != nil {
		return &pollingFailed, true, fmt.Errorf("building async operation poll request for %s: %+v", p.id, err)
	}
	req.URL.RawQuery = p.asyncOperationURL.RawQuery

	resp, err := req.Execute(ctx)
	if err != nil {
		return &pollingFailed, true, fmt.Errorf("polling async operation for %s: %+v", p.id, err)
	}

	if resp == nil || resp.StatusCode == http.StatusAccepted {
		return nil, false, nil
	}

	var op struct {
		Status string `json:"status"`
		Error  *struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := resp.Unmarshal(&op); err != nil {
		return &pollingFailed, true, fmt.Errorf("unmarshaling async operation status for %s: %+v", p.id, err)
	}

	switch strings.ToLower(op.Status) {
	case "succeeded":
		return &pollingSuccess, true, nil

	case "failed":
		msg := fmt.Sprintf("creating %s failed", p.id)
		if op.Error != nil && (op.Error.Code != "" || op.Error.Message != "") {
			msg = fmt.Sprintf("creating %s failed (%s): %s", p.id, op.Error.Code, op.Error.Message)
		}

		return &pollingFailed, true, pollers.PollingFailedError{
			HttpResponse: resp,
			Message:      msg,
		}

	case "canceled", "cancelled":
		return &pollers.PollResult{Status: pollers.PollingStatusCancelled}, true, pollers.PollingCancelledError{
			HttpResponse: resp,
			Message:      fmt.Sprintf("creating %s was cancelled", p.id),
		}
	}

	return nil, false, nil
}
