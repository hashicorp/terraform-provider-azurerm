// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cloudhealth

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cloudhealth/2026-11-01/entities"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cloudhealth/2026-11-01/healthmodels"
	"github.com/hashicorp/terraform-provider-azurerm/internal/locks"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

// CloudHealth creates a root Entity for each Health Model and uses the lowercase model name.
func defaultRootEntityName(healthModelName string) string {
	return strings.ToLower(healthModelName)
}

func isRootEntity(id entities.EntityId) bool {
	return strings.EqualFold(id.EntityName, id.HealthmodelName)
}

func rootEntityLockKey(id entities.EntityId) string {
	return entities.NewEntityID(id.SubscriptionId, id.ResourceGroupName, id.HealthmodelName, defaultRootEntityName(id.HealthmodelName)).ID()
}

func lockRootEntity(id entities.EntityId) func() {
	if !isRootEntity(id) {
		return func() {}
	}
	key := rootEntityLockKey(id)
	locks.ByID(key)
	return func() { locks.UnlockByID(key) }
}

func isDefaultRootEntity(model *entities.Entity, healthModelName string) bool {
	if model == nil || model.Properties == nil {
		return false
	}

	props := model.Properties

	if props.ProvisioningState != nil && *props.ProvisioningState != entities.HealthModelProvisioningStateSucceeded {
		return false
	}

	if props.DisplayName == nil || *props.DisplayName != defaultRootEntityName(healthModelName) {
		return false
	}

	if props.CanvasPosition == nil || props.CanvasPosition.X != 0 || props.CanvasPosition.Y != 0 {
		return false
	}

	if props.Impact != nil && *props.Impact != entities.EntityImpactStandard {
		return false
	}

	if props.HealthObjective != nil || props.Icon != nil {
		return false
	}

	if props.Alerts != nil && (props.Alerts.Unhealthy != nil || props.Alerts.Degraded != nil) {
		return false
	}

	if g := props.SignalGroups; g != nil && (g.AzureResource != nil || g.AzureLogAnalytics != nil || g.AzureMonitorWorkspace != nil || g.Dependencies != nil || g.External != nil) {
		return false
	}

	if props.SignalAggregationGroups != nil && len(*props.SignalAggregationGroups) > 0 {
		return false
	}

	if props.Tags != nil && len(*props.Tags) > 0 {
		return false
	}

	if props.DiscoveredBy != nil && *props.DiscoveredBy != "" {
		return false
	}

	return true
}

func resetRootEntityPayload(healthModelName string) entities.Entity {
	return entities.Entity{
		Properties: &entities.EntityProperties{
			DisplayName:    pointer.To(defaultRootEntityName(healthModelName)),
			CanvasPosition: &entities.EntityCoordinates{X: 0, Y: 0},
			Impact:         pointer.To(entities.EntityImpactStandard),
		},
	}
}

func resetRootHealthModelEntity(ctx context.Context, entitiesClient *entities.EntitiesClient, healthModelsClient *healthmodels.HealthModelsClient, id entities.EntityId) error {
	lockKey := rootEntityLockKey(id)
	locks.ByID(lockKey)
	defer locks.UnlockByID(lockKey)

	parentId := healthmodels.NewHealthmodelID(id.SubscriptionId, id.ResourceGroupName, id.HealthmodelName)

	existing, err := entitiesClient.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(existing.HttpResponse) {
			gone, parentErr := healthModelIsGone(ctx, healthModelsClient, parentId)
			if parentErr != nil {
				return fmt.Errorf("checking parent %s while resetting root %s: %+v", parentId, id, parentErr)
			}
			if gone {
				return nil
			}
		}
		return fmt.Errorf("retrieving root %s for reset: %+v", id, err)
	}

	resp, err := entitiesClient.CreateOrUpdate(ctx, id, resetRootEntityPayload(id.HealthmodelName))
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			gone, parentErr := healthModelIsGone(ctx, healthModelsClient, parentId)
			if parentErr != nil {
				return fmt.Errorf("checking parent %s while resetting root %s: %+v", parentId, id, parentErr)
			}
			if gone {
				return nil
			}
		}
		return fmt.Errorf("resetting root %s: %+v", id, err)
	}

	if err := resp.Poller.PollUntilDone(ctx); err != nil {
		gone, parentErr := healthModelIsGone(ctx, healthModelsClient, parentId)
		if parentErr == nil && gone {
			return nil
		}
		return fmt.Errorf("polling after resetting root %s: %+v", id, err)
	}

	return nil
}

func healthModelIsGone(ctx context.Context, client *healthmodels.HealthModelsClient, id healthmodels.HealthmodelId) (bool, error) {
	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return true, nil
		}
		return false, err
	}

	return false, nil
}

// suppressRootEntityNameCaseDiff avoids replacing a mixed-case root Entity when a config switches to root_entity_name.
func suppressRootEntityNameCaseDiff(_, oldValue, newValue string, d *pluginsdk.ResourceData) bool {
	if oldValue == "" || newValue == "" || !strings.EqualFold(oldValue, newValue) {
		return false
	}
	if d.HasChange("health_model_id") {
		return false
	}

	healthModelId, err := entities.ParseHealthmodelID(d.Get("health_model_id").(string))
	if err != nil {
		return false
	}

	return strings.EqualFold(oldValue, healthModelId.HealthmodelName)
}
