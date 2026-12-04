// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hashicorp/go-azure-sdk/resource-manager/datafactory/2018-06-01/linkedservices"
	datafactoryclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/datafactory/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/datafactory/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/jackofallops/kermit/sdk/datafactory/2018-06-01/datafactory"
)

func ImportDataFactoryLinkedService(expectType datafactory.TypeBasicLinkedService) pluginsdk.ImporterFunc {
	return func(ctx context.Context, d *pluginsdk.ResourceData, meta any) (data []*pluginsdk.ResourceData, err error) {
		id, err := parse.LinkedServiceID(d.Id())
		if err != nil {
			return nil, err
		}

		client := datafactoryclient.From(meta).LinkedServiceClient
		resp, err := client.Get(ctx, id.ResourceGroup, id.FactoryName, id.Name, "")
		if err != nil {
			return nil, fmt.Errorf("retrieving Data Factory %s: %+v", *id, err)
		}

		byteArr, err := json.Marshal(resp.Properties)
		if err != nil {
			return nil, err
		}

		var m map[string]*json.RawMessage
		if err = json.Unmarshal(byteArr, &m); err != nil {
			return nil, err
		}

		t := ""
		if v, ok := m["type"]; ok && v != nil {
			if err := json.Unmarshal(*v, &t); err != nil {
				return nil, err
			}
			delete(m, "type")
		}

		if datafactory.TypeBasicLinkedService(t) != expectType {
			return nil, fmt.Errorf("data factory linked service has mismatched type, expected: %q, got %q", expectType, t)
		}

		return []*pluginsdk.ResourceData{d}, nil
	}
}

func ImportDataFactoryLinkedServiceOfType(expectedType string) pluginsdk.ImporterFunc {
	return func(ctx context.Context, d *pluginsdk.ResourceData, meta any) ([]*pluginsdk.ResourceData, error) {
		id, err := linkedservices.ParseLinkedServiceID(d.Id())
		if err != nil {
			return nil, err
		}

		client := datafactoryclient.From(meta).LinkedServicesClient

		resp, err := client.Get(ctx, *id, linkedservices.DefaultGetOperationOptions())
		if err != nil {
			return nil, fmt.Errorf("retrieving %s: %+v", id, err)
		}

		if resp.Model == nil {
			return nil, fmt.Errorf("retrieving %s: `model` was nil", id)
		}

		if resp.Model.Properties == nil {
			return nil, fmt.Errorf("retrieving %s: `properties` was nil", id)
		}

		if actualType := resp.Model.Properties.LinkedService().Type; !strings.EqualFold(actualType, expectedType) {
			return nil, fmt.Errorf("data factory linked service has mismatched type, expected: %q, got %q", expectedType, actualType)
		}

		return []*pluginsdk.ResourceData{d}, nil
	}
}
