// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"errors"
	"fmt"
	"slices"

	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/endpoints"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func SupportsBothHttpAndHttps(input []any, key string) error {
	if len(input) == 0 {
		return fmt.Errorf("expected `%s` to be a list of string", key)
	}

	for _, str := range input {
		_, ok := str.(string)
		if !ok {
			return fmt.Errorf("expected `%s` to contain only strings", key)
		}
	}

	protocols := pluginsdk.ExpandStringSlice(input)
	if !slices.Contains(*protocols, string(endpoints.DestinationProtocolHTTP)) || !slices.Contains(*protocols, string(endpoints.DestinationProtocolHTTPS)) {
		return errors.New("'https_redirect_enabled' and 'supported_protocols' conflict. The 'https_redirect_enabled' field cannot be set to 'true' unless the 'supported_protocols' field contains both 'Http' and 'Https'")
	}

	return nil
}
