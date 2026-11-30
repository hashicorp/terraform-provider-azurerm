// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build externalprovider

package testclient

import (
	"context"
	"testing"

	"github.com/hashicorp/go-azure-sdk/sdk/environments"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/common"
	advisorclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/advisor/client"
)

// This is here because nothing else runs a service's lookup against the stand-in without signing in to Azure: every acceptance test's checks
// depend on a lookup building its clients on demand, once, when it is handed something other than the provider's client.
func TestOnDemandClient_buildsAServiceOnce(t *testing.T) {
	client := &onDemandClient{
		account:     &account.ResourceManagerAccount{SubscriptionId: "00000000-0000-0000-0000-000000000000"},
		options:     &common.ClientOptions{Authorizers: &common.Authorizers{}, Environment: *environments.AzurePublic()},
		stopContext: context.Background(),
		services:    make(map[string]any),
	}

	first := advisorclient.From(client)
	if first == nil || first.RecommendationsClient == nil {
		t.Fatal("expected the lookup to build the service's clients")
	}

	if second := advisorclient.From(client); second != first {
		t.Fatal("expected the lookup to return the clients it built the first time")
	}

	if account.From(client).SubscriptionId != client.account.SubscriptionId {
		t.Fatal("expected the stand-in to hand back its account")
	}
}
