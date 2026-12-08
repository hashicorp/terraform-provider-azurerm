// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_external_auth

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/externalauths"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	redhatopenshiftclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/redhatopenshift/client"
)

func (r Resource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			id, err := externalauths.ParseExternalAuthID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}
			var config RedHatHcpOpenShiftExternalAuthModel
			if err := metadata.Decode(&config); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}
			parameters, err := expandHcpOpenShiftExternalAuth(config)
			if err != nil {
				return err
			}
			if err := redhatopenshiftclient.From(metadata.Client).ExternalAuthsClient.CreateOrUpdateThenPoll(ctx, *id, *parameters); err != nil {
				return fmt.Errorf("updating %s: %+v", id, err)
			}
			return nil
		},
	}
}
