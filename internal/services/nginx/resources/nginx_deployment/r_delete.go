// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package nginx_deployment

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/nginx/2025-11-01/nginxdeployments"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	nginxclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/nginx/client"
)

func (m Resource) Delete() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, meta sdk.ResourceMetaData) error {
			client := nginxclient.From(meta.Client).NginxDeployments
			id, err := nginxdeployments.ParseNginxDeploymentID(meta.ResourceData.Id())
			if err != nil {
				return err
			}

			if err := client.DeploymentsDeleteThenPoll(ctx, *id); err != nil {
				return fmt.Errorf("deleting %s: %+v", id, err)
			}

			return nil
		},
	}
}
