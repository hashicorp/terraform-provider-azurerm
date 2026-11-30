// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build externalprovider

package testclient

import (
	"context"
	"fmt"
	"sync"

	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/options"
	"github.com/hashicorp/terraform-provider-azurerm/internal/common"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
)

var (
	_ sdk.ClientProvider = &onDemandClient{}
	_ common.OnDemand    = &onDemandClient{}
)

// onDemandClient stands in for the provider's client. It signs in the same way, then builds a service's clients the first time a check asks for
// them, so a test is built with the services its checks use and not with all of them.
type onDemandClient struct {
	account     *account.ResourceManagerAccount
	options     *common.ClientOptions
	stopContext context.Context

	lock     sync.Mutex
	services map[string]any
}

func build(ctx context.Context, builder options.Builder) (sdk.ClientProvider, error) {
	resourceManagerAccount, o, err := options.Build(ctx, builder)
	if err != nil {
		return nil, err
	}

	return &onDemandClient{
		account:     resourceManagerAccount,
		options:     o,
		stopContext: ctx,
		services:    make(map[string]any),
	}, nil
}

func (c *onDemandClient) ClientAccount() *account.ResourceManagerAccount {
	return c.account
}

func (c *onDemandClient) ClientStopContext() context.Context {
	return c.stopContext
}

func (c *onDemandClient) UserFeatures() features.UserFeatures {
	return c.options.Features
}

func (c *onDemandClient) ServiceClient(name string, build func(o *common.ClientOptions) (any, error)) any {
	c.lock.Lock()
	defer c.lock.Unlock()

	if existing, ok := c.services[name]; ok {
		return existing
	}

	built, err := build(c.options)
	if err != nil {
		// a lookup has no error to return, and the provider itself would have refused to start
		panic(fmt.Sprintf("building the %s clients: %+v", name, err))
	}

	c.services[name] = built

	return built
}
