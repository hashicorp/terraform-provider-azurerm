// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_external_auth

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/externalauths"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	redhatopenshiftclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/redhatopenshift/client"
)

func (r Resource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			id, err := externalauths.ParseExternalAuthID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}
			resp, err := redhatopenshiftclient.From(metadata.Client).ExternalAuthsClient.Get(ctx, *id)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return metadata.MarkAsGone(id)
				}
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}
			if resp.Model == nil {
				return fmt.Errorf("retrieving %s: `model` was nil", id)
			}
			return r.flatten(metadata, *id, *resp.Model)
		},
	}
}
