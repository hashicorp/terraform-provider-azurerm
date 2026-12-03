// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package api_management_notification_recipient_email

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/apimanagement/2023-05-01-preview/notificationrecipientemail"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	apimanagementclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/apimanagement/client"
)

func (r Resource) Delete() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := apimanagementclient.From(metadata.Client).NotificationRecipientEmailClient

			id, err := notificationrecipientemail.ParseRecipientEmailID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			if _, err = client.Delete(ctx, *id); err != nil {
				return fmt.Errorf("deleting %s: %+v", id, err)
			}

			return nil
		},
	}
}
