// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package clients

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/options"
	"github.com/hashicorp/terraform-provider-azurerm/internal/resourceproviders"
)

type ResourceManagerAccount = account.ResourceManagerAccount

type ClientBuilder = options.Builder

func Build(ctx context.Context, builder ClientBuilder) (*Client, error) {
	resourceManagerAccount, o, err := options.Build(ctx, builder)
	if err != nil {
		return nil, err
	}

	if builder.RecordingWithVCR() {
		builder.Features.EnhancedValidation.ResourceProviders = false
		builder.Features.EnhancedValidation.Locations = false
	}

	client := Client{
		Account: resourceManagerAccount,
	}

	if err := client.Build(ctx, o); err != nil {
		return nil, fmt.Errorf("building Client: %+v", err)
	}

	if builder.Features.EnhancedValidation.Locations {
		ctx2, cancel := context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()

		location.CacheSupportedLocations(ctx2, o.ResourceManagerEndpoint)
	}

	if builder.Features.EnhancedValidation.ResourceProviders {
		subscriptionId := commonids.NewSubscriptionID(client.Account.SubscriptionId)

		ctx2, cancel := context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()

		if err := resourceproviders.CacheSupportedProviders(ctx2, client.Resource.ResourceProvidersClient, subscriptionId); err != nil {
			log.Printf("[DEBUG] error retrieving providers: %s. Enhanced validation will be unavailable", err)
		}
	}

	return &client, nil
}
