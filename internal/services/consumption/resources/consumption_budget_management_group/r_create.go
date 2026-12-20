// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package consumption_budget_management_group

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/consumption/2019-10-01/budgets"
	"github.com/hashicorp/terraform-provider-azurerm/helpers/tf"
	"github.com/hashicorp/terraform-provider-azurerm/internal/custompollers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	consumptionclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/consumption/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/consumption/helpers"
)

var (
	// The Consumption API is eventually consistent with Management Groups, so creating a budget for a Management Group that was just
	// created can return a 404 for a while. Bound how long the `Create` retries a 404 before surfacing it.
	managementGroupCreateRetryInterval = 10 * time.Second
	managementGroupCreateRetryAttempts = 18
)

func (r Resource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := consumptionclient.From(metadata.Client).BudgetsClient

			var config ManagementGroupConsumptionBudgetModel
			if err := metadata.Decode(&config); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			id := budgets.NewScopedBudgetID(config.ManagementGroupId, config.Name)

			if !features.From(metadata.Client).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
				existing, err := client.Get(ctx, id)
				if err != nil {
					if !response.WasNotFound(existing.HttpResponse) {
						return fmt.Errorf("checking for presence of existing %s: %+v", id, err)
					}
				}

				if !response.WasNotFound(existing.HttpResponse) {
					return tf.ImportAsExistsError(r.ResourceType(), id.ID())
				}
			}

			timePeriod, err := helpers.ExpandConsumptionBudgetTimePeriodFromModel(config.TimePeriod)
			if err != nil {
				return fmt.Errorf("expanding `time_period`: %+v", err)
			}

			parameters := budgets.Budget{
				Name: pointer.To(id.BudgetName),
				Properties: &budgets.BudgetProperties{
					Amount:        config.Amount,
					Category:      budgets.CategoryTypeCost,
					Filter:        helpers.ExpandConsumptionBudgetFilterFromModel(config.Filter),
					Notifications: expandConsumptionBudgetMgmtNotificationsFromModel(config.Notification),
					TimeGrain:     budgets.TimeGrainType(config.TimeGrain),
					TimePeriod:    *timePeriod,
				},
			}

			if config.Etag != "" {
				parameters.ETag = pointer.To(config.Etag)
			}

			for attempt := 1; ; attempt++ {
				resp, err := client.CreateOrUpdate(ctx, id, parameters)
				if err == nil {
					break
				}

				if !response.WasNotFound(resp.HttpResponse) || attempt >= managementGroupCreateRetryAttempts {
					return fmt.Errorf("creating %s: %+v", id, err)
				}

				log.Printf("[DEBUG] Creation of %s returned a 404 (attempt %d of %d), likely due to the Management Group being newly created - retrying in %s", id, attempt, managementGroupCreateRetryAttempts, managementGroupCreateRetryInterval)
				select {
				case <-ctx.Done():
					return fmt.Errorf("creating %s: %+v", id, ctx.Err())
				case <-time.After(managementGroupCreateRetryInterval):
				}
			}

			// The Consumption API can also return a 404 for a budget right after it was created, wait for it to become available
			log.Printf("[DEBUG] Waiting for %s to become available", id)
			poller := custompollers.NewEventualConsistencyPoller(1, func(pollerCtx context.Context) (*http.Response, error) {
				resp, err := client.Get(pollerCtx, id)
				return resp.HttpResponse, err
			}, nil)
			if err := poller.PollUntilDone(ctx); err != nil {
				return fmt.Errorf("waiting for %s to become available: %+v", id, err)
			}

			metadata.SetID(id)
			return nil
		},
	}
}

func expandConsumptionBudgetMgmtNotificationsFromModel(input []ConsumptionBudgetMgmtNotificationModel) *map[string]budgets.Notification {
	if len(input) == 0 {
		return nil
	}

	notifications := make(map[string]budgets.Notification)
	for _, n := range input {
		notification := budgets.Notification{
			Enabled:   n.Enabled,
			Operator:  budgets.OperatorType(n.Operator),
			Threshold: float64(n.Threshold),
		}

		thresholdType := budgets.ThresholdType(n.ThresholdType)
		notification.ThresholdType = &thresholdType

		notification.ContactEmails = n.ContactEmails

		notificationKey := fmt.Sprintf("%s_%s_%f_Percent", string(thresholdType), string(notification.Operator), notification.Threshold)
		notifications[notificationKey] = notification
	}

	return &notifications
}
