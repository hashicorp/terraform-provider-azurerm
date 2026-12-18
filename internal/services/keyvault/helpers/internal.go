// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/Azure/go-autorest/autorest"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/keyvault"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	keyvaultclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/keyvault/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type DeleteAndPurgeNestedItem interface {
	DeleteNestedItem(ctx context.Context) (autorest.Response, error)
	NestedItemHasBeenDeleted(ctx context.Context) (autorest.Response, error)
	PurgeNestedItem(ctx context.Context) (autorest.Response, error)
	NestedItemHasBeenPurged(ctx context.Context) (autorest.Response, error)
}

func DeleteAndOptionallyPurge(ctx context.Context, description string, shouldPurge bool, helper DeleteAndPurgeNestedItem) error {
	timeout, ok := ctx.Deadline()
	if !ok {
		return errors.New("context is missing a timeout")
	}

	log.Printf("[DEBUG] Deleting %s..", description)
	if resp, err := helper.DeleteNestedItem(ctx); err != nil {
		if response.WasNotFound(resp.Response) {
			return nil
		}

		return fmt.Errorf("deleting %s: %+v", description, err)
	}
	log.Printf("[DEBUG] Waiting for %s to finish deleting..", description)
	stateConf := &pluginsdk.StateChangeConf{
		Pending: []string{"InProgress"},
		Target:  []string{"NotFound"},
		Refresh: func() (any, string, error) {
			item, err := helper.NestedItemHasBeenDeleted(ctx)
			if err != nil {
				if response.WasNotFound(item.Response) {
					return item, "NotFound", nil
				}

				return nil, "Error", err
			}

			return item, "InProgress", nil
		},
		ContinuousTargetOccurence: 3,
		PollInterval:              5 * time.Second,
		Timeout:                   time.Until(timeout),
	}
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return fmt.Errorf("waiting for %s to be deleted: %+v", description, err)
	}
	log.Printf("[DEBUG] Deleted %s.", description)

	if !shouldPurge {
		log.Printf("[DEBUG] Skipping purging of %s as opted-out..", description)
		return nil
	}

	log.Printf("[DEBUG] Purging %s..", description)
	if err := pluginsdk.Retry(time.Until(timeout), func() *pluginsdk.RetryError {
		_, err := helper.PurgeNestedItem(ctx)
		if err == nil {
			return nil
		}
		if strings.Contains(err.Error(), "is currently being deleted") {
			return pluginsdk.RetryableError(fmt.Errorf("%s is currently being deleted, retrying", description))
		}
		return pluginsdk.NonRetryableError(fmt.Errorf("purging of %s : %+v", description, err))
	}); err != nil {
		return err
	}

	log.Printf("[DEBUG] Waiting for %s to finish purging..", description)
	stateConf = &pluginsdk.StateChangeConf{
		Pending: []string{"InProgress"},
		Target:  []string{"NotFound"},
		Refresh: func() (any, string, error) {
			item, err := helper.NestedItemHasBeenPurged(ctx)
			if err != nil {
				if response.WasNotFound(item.Response) {
					return item, "NotFound", nil
				}

				return nil, "Error", err
			}

			return item, "InProgress", nil
		},
		ContinuousTargetOccurence: 3,
		PollInterval:              5 * time.Second,
		Timeout:                   time.Until(timeout),
	}
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return fmt.Errorf("waiting for %s to finish purging: %+v", description, err)
	}
	log.Printf("[DEBUG] Purged %s.", description)

	return nil
}

func KeyVaultChildItemRefreshFunc(ctx context.Context, secretUri string) pluginsdk.StateRefreshFunc {
	return func() (any, string, error) {
		log.Printf("[DEBUG] Checking to see if KeyVault Secret %q is available..", secretUri)

		PTransport := &http.Transport{Proxy: http.ProxyFromEnvironment}

		client := &http.Client{
			Transport: PTransport,
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, secretUri, nil)
		if err != nil {
			return nil, "pending", fmt.Errorf("building request to check secret at %q: %+v", secretUri, err)
		}

		conn, err := client.Do(req)
		if err != nil {
			log.Printf("[DEBUG] Didn't find KeyVault secret at %q", secretUri)
			return nil, "pending", fmt.Errorf("checking secret at %q: %+v", secretUri, err)
		}

		defer conn.Body.Close()

		log.Printf("[DEBUG] Found KeyVault Secret %q", secretUri)
		return "available", "available", nil
	}
}

func NestedItemResourceImporter(ctx context.Context, d *pluginsdk.ResourceData, meta any) ([]*pluginsdk.ResourceData, error) {
	keyVaultsClient := keyvaultclient.From(meta)
	subscriptionId := account.From(meta).SubscriptionId
	id, err := keyvault.ParseNestedItemID(d.Id(), keyvault.VersionTypeAny, keyvault.NestedItemTypeAny)
	if err != nil {
		return []*pluginsdk.ResourceData{d}, err
	}

	subscriptionResourceId := commonids.NewSubscriptionID(subscriptionId)
	keyVaultId, err := keyVaultsClient.KeyVaultIDFromBaseUrl(ctx, subscriptionResourceId, id.KeyVaultBaseURL)
	if err != nil {
		return []*pluginsdk.ResourceData{d}, fmt.Errorf("retrieving the Resource ID the Key Vault at URL %q: %+v", id.KeyVaultBaseURL, err)
	}
	d.Set("key_vault_id", keyVaultId)

	if features.From(meta).KeyVault.SetValueWoVersionOnImport && d.GetRawConfig().Type().HasAttribute("value_wo_version") {
		d.Set("value_wo_version", 1)
	}

	return []*pluginsdk.ResourceData{d}, nil
}
