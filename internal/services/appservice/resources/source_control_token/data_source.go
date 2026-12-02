// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package source_control_token

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/web/2023-01-01/resourceproviders"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	appserviceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/appservice/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

func (d DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"type": {
			Description: "The Token type.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ValidateFunc: validation.StringInSlice([]string{
				"Bitbucket",
				"Dropbox",
				"GitHub",
				"OneDrive",
			}, false),
		},
	}
}

func (d DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"token": {
			Description: "The GitHub Token value.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
			Sensitive:   true,
		},

		"token_secret": {
			Type:      pluginsdk.TypeString,
			Computed:  true,
			Sensitive: true,
		},
	}
}

func (d DataSource) ModelObject() any {
	return &AppServiceSourceControlTokenModel{}
}

func (d DataSource) ResourceType() string {
	return "azurerm_source_control_token"
}

func (d DataSource) Description() string {
	return "Use this data source to access information about an existing App Service Source Control Token."
}

func (d DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := appserviceclient.From(metadata.Client).ResourceProvidersClient

			var sourceControlToken AppServiceSourceControlTokenModel
			if err := metadata.Decode(&sourceControlToken); err != nil {
				return fmt.Errorf("decoding %+v", err)
			}
			id := resourceproviders.NewSourceControlID(sourceControlToken.Type)

			resp, err := client.GetSourceControl(ctx, id)
			if err != nil {
				return fmt.Errorf("reading %s: %+v", id, err)
			}

			if model := resp.Model; model != nil {
				if props := model.Properties; props != nil {
					sourceControlToken.Token = pointer.From(props.Token)
					sourceControlToken.TokenSecret = pointer.From(props.TokenSecret)
				}
			}

			metadata.SetID(id)

			return metadata.Encode(&sourceControlToken)
		},
	}
}
