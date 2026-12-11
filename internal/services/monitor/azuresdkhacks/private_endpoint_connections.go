// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package azuresdkhacks

import (
	"context"
	"net/http"

	"github.com/hashicorp/go-azure-sdk/resource-manager/monitor/2023-04-03/azuremonitorworkspaces"
	"github.com/hashicorp/go-azure-sdk/sdk/client"
	"github.com/hashicorp/go-azure-sdk/sdk/odata"
)

// The private endpoint connection operations of `Microsoft.Monitor/accounts` are not defined in the Azure Monitor
// Workspace API specification, so they are not available in the Azure SDK for Go. The service does accept them.
//
// TODO: remove this once the specification defines the operations and they are available in the SDK, tracked by
// https://github.com/hashicorp/terraform-provider-azurerm/issues/27903 and
// upstream at https://github.com/Azure/azure-rest-api-specs/pull/48717#issuecomment-7635460222 for now.

type PrivateEndpointConnectionsClient struct {
	client *azuremonitorworkspaces.AzureMonitorWorkspacesClient
}

func NewPrivateEndpointConnectionsClient(client *azuremonitorworkspaces.AzureMonitorWorkspacesClient) PrivateEndpointConnectionsClient {
	return PrivateEndpointConnectionsClient{
		client: client,
	}
}

type UpdatePrivateEndpointConnectionOperationResponse struct {
	HttpResponse *http.Response
	OData        *odata.OData
}

// Update updates the state of the private endpoint connection named `name` on the Azure Monitor Workspace `id`.
func (c PrivateEndpointConnectionsClient) Update(ctx context.Context, id azuremonitorworkspaces.AccountId, name string, input azuremonitorworkspaces.PrivateEndpointConnection) (result UpdatePrivateEndpointConnectionOperationResponse, err error) {
	opts := client.RequestOptions{
		ContentType: "application/json; charset=utf-8",
		ExpectedStatusCodes: []int{
			http.StatusOK,
			http.StatusCreated,
		},
		HttpMethod: http.MethodPut,
		Path:       id.ID() + "/privateEndpointConnections/" + name,
	}

	req, err := c.client.Client.NewRequest(ctx, opts)
	if err != nil {
		return
	}

	if err = req.Marshal(input); err != nil {
		return
	}

	var resp *client.Response
	resp, err = req.Execute(ctx)
	if resp != nil {
		result.OData = resp.OData
		result.HttpResponse = resp.Response
	}

	return
}
