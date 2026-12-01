// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	paloaltoclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/paloalto/client"
)

func ValidateStrataCloudManagerTenantNameExists(ctx context.Context, client sdk.ClientProvider, subscriptionId string, tenantName string) error {
	if strings.TrimSpace(tenantName) == "" {
		return errors.New("strata cloud manager tenant name cannot be empty")
	}

	subscriptionIdParsed := commonids.NewSubscriptionID(subscriptionId)

	resp, err := paloaltoclient.From(client).PaloAltoNetworksCloudngfws.PaloAltoNetworksCloudngfwOperationslistCloudManagerTenants(ctx, subscriptionIdParsed)
	if err != nil {
		return fmt.Errorf("retrieving list of available Strata Cloud Manager tenants: %+v", err)
	}

	if resp.Model == nil || resp.Model.Value == nil {
		return errors.New("unable to retrieve list of available Strata Cloud Manager tenants")
	}

	availableTenants := resp.Model.Value
	for _, tenant := range availableTenants {
		if strings.EqualFold(tenant, tenantName) {
			return nil
		}
	}

	return fmt.Errorf("strata cloud manager tenant `%s` is not available. Available tenants are: %s", tenantName, strings.Join(availableTenants, ", "))
}
