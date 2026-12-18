// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// Package timeouts gives an untyped resource the context each of its functions should run under. That context ends when Terraform is
// stopped or when the resource's timeout for that operation passes, whichever comes first. Each function takes the `meta` the resource was
// handed, and the caller must call the cancel function it gets back.
package timeouts

import (
	"context"
	"time"

	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

// ForCreate returns the context for a resource's create.
func ForCreate(meta any, d *pluginsdk.ResourceData) (context.Context, context.CancelFunc) {
	return buildWithTimeout(meta, d.Timeout(pluginsdk.TimeoutCreate))
}

// ForCreateUpdate returns the context for a function that does both: the create timeout for a new resource, the update timeout otherwise.
func ForCreateUpdate(meta any, d *pluginsdk.ResourceData) (context.Context, context.CancelFunc) {
	if d.IsNewResource() {
		return ForCreate(meta, d)
	}

	return ForUpdate(meta, d)
}

// ForDelete returns the context for a resource's delete.
func ForDelete(meta any, d *pluginsdk.ResourceData) (context.Context, context.CancelFunc) {
	return buildWithTimeout(meta, d.Timeout(pluginsdk.TimeoutDelete))
}

// ForRead returns the context for a resource's or data source's read.
func ForRead(meta any, d *pluginsdk.ResourceData) (context.Context, context.CancelFunc) {
	return buildWithTimeout(meta, d.Timeout(pluginsdk.TimeoutRead))
}

// ForUpdate returns the context for a resource's update.
func ForUpdate(meta any, d *pluginsdk.ResourceData) (context.Context, context.CancelFunc) {
	return buildWithTimeout(meta, d.Timeout(pluginsdk.TimeoutUpdate))
}

func buildWithTimeout(meta any, timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(account.StopContext(meta), timeout)
}
