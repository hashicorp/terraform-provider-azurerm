// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sdk

import (
	"context"
	"net/http"

	"github.com/hashicorp/go-azure-sdk/sdk/client"
	"github.com/hashicorp/go-azure-sdk/sdk/odata"
)

// Copyright (c) Microsoft Corporation. All rights reserved.
// Licensed under the MIT License. See NOTICE.txt in the project root for license information.

type ValidateResourcesOperationResponse struct {
	HttpResponse *http.Response
	OData        *odata.OData
	Model        *ResourceValidationResponse
}

// ValidateResources ...
func (c PreflightClient) ValidateResources(ctx context.Context, input ResourceValidationRequest) (result ValidateResourcesOperationResponse, err error) {
	opts := client.RequestOptions{
		ContentType: "application/json; charset=utf-8",
		ExpectedStatusCodes: []int{
			http.StatusOK,
		},
		HttpMethod: http.MethodPost,
		Path:       "/providers/Microsoft.Resources/validateResources",
	}

	req, err := c.Client.NewRequest(ctx, opts)
	if err != nil {
		return result, err
	}

	if err = req.Marshal(input); err != nil {
		return result, err
	}

	var resp *client.Response
	resp, err = req.Execute(ctx)
	if resp != nil {
		result.OData = resp.OData
		result.HttpResponse = resp.Response
	}
	if err != nil {
		return result, err
	}

	var model ResourceValidationResponse
	result.Model = &model
	if err = resp.Unmarshal(result.Model); err != nil {
		return result, err
	}

	return result, err
}
