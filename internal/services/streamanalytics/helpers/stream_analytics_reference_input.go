// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/go-azure-sdk/resource-manager/streamanalytics/2020-03-01/inputs"
	streamanalyticsclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/streamanalytics/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func ImportStreamAnalyticsReferenceInput(expectType string) pluginsdk.ImporterFunc {
	return func(ctx context.Context, d *pluginsdk.ResourceData, meta any) (data []*pluginsdk.ResourceData, err error) {
		id, err := inputs.ParseInputID(d.Id())
		if err != nil {
			return nil, err
		}

		client := streamanalyticsclient.From(meta).InputsClient
		resp, err := client.Get(ctx, *id)
		if err != nil {
			return nil, fmt.Errorf("retrieving %s: %+v", *id, err)
		}

		if model := resp.Model; model != nil {
			if props := model.Properties; props != nil {
				reference, ok := props.(inputs.ReferenceInputProperties)
				if !ok {
					return nil, errors.New("converting to Reference Input: it is another kind of input")
				}

				var actualType string

				if _, ok := reference.Datasource.(inputs.BlobReferenceInputDataSource); ok {
					actualType = "Microsoft.Storage/Blob"
				}
				if _, ok := reference.Datasource.(inputs.AzureSqlReferenceInputDataSource); ok {
					actualType = "Microsoft.Sql/Server/Database"
				}

				if actualType != expectType {
					return nil, fmt.Errorf("stream analytics reference input has mismatched type, expected: %q, got %q", expectType, actualType)
				}
			}
		}
		return []*pluginsdk.ResourceData{d}, nil
	}
}
