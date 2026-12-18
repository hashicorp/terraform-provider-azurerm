// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_managed_namespace

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-06-01/fleetmanagednamespaces"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	containersclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

//go:generate go run ../../../../tools/generator-tests resourceidentity -properties "name" -compare-values "subscription_id:kubernetes_fleet_manager_id,resource_group_name:kubernetes_fleet_manager_id,fleet_name:kubernetes_fleet_manager_id" -test-env-vars "ARM_TEST_KUBERNETES_FLEET_WITH_HUB_ID,ARM_TEST_KUBERNETES_FLEET_WITH_HUB_LOCATION"

type Resource struct{}

var (
	_ sdk.ResourceWithUpdate   = Resource{}
	_ sdk.ResourceWithIdentity = Resource{}
)

func (Resource) ResourceType() string { return "azurerm_kubernetes_fleet_managed_namespace" }
func (Resource) Description() string  { return "Manages a Kubernetes Fleet Managed Namespace." }
func (Resource) ModelObject() any     { return &Model{} }
func (Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return fleetmanagednamespaces.ValidateManagedNamespaceID
}

func (Resource) Identity() resourceids.ResourceId {
	return &fleetmanagednamespaces.ManagedNamespaceId{}
}

func (r Resource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			var model Model
			if err := metadata.Decode(&model); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}
			fleet, err := commonids.ParseKubernetesFleetID(model.KubernetesFleetManagerId)
			if err != nil {
				return err
			}
			id := fleetmanagednamespaces.NewManagedNamespaceID(fleet.SubscriptionId, fleet.ResourceGroupName, fleet.FleetName, model.Name)
			client := containersclient.From(metadata.Client).FleetManagedNamespacesClient
			if !features.From(metadata.Client).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
				existing, err := client.Get(ctx, id)
				if err != nil && !response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("checking for the presence of an existing %s: %+v", id, err)
				}
				if !response.WasNotFound(existing.HttpResponse) {
					return metadata.ResourceRequiresImport(r.ResourceType(), id)
				}
			}
			placement, err := expandPlacement(model.placement())
			if err != nil {
				return err
			}
			payload := fleetmanagednamespaces.FleetManagedNamespace{
				Location: location.Normalize(model.Location),
				Tags:     tags.Expand(model.Tags),
				Properties: &fleetmanagednamespaces.FleetManagedNamespaceProperties{
					AdoptionPolicy:             fleetmanagednamespaces.AdoptionPolicy(model.AdoptionPolicy),
					DeletePolicy:               fleetmanagednamespaces.DeletePolicy(model.DeletePolicy),
					ManagedNamespaceProperties: expandNamespace(model),
					PropagationPolicy:          placement,
				},
			}
			if err := client.CreateOrUpdateCallbackThenPoll(ctx, id, payload, fleetmanagednamespaces.DefaultCreateOrUpdateOperationOptions(), metadata.SetIDAndIdentityCallback(&id)); err != nil {
				return fmt.Errorf("creating %s: %+v", id, err)
			}
			metadata.SetID(id)
			if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, &id); err != nil {
				return fmt.Errorf("setting identity for %s: %+v", id, err)
			}
			return nil
		},
	}
}

func (Resource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			id, err := fleetmanagednamespaces.ParseManagedNamespaceID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}
			var model Model
			if err := metadata.Decode(&model); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}
			client := containersclient.From(metadata.Client).FleetManagedNamespacesClient
			existing, err := client.Get(ctx, *id)
			if err != nil {
				return fmt.Errorf("retrieving %s: %+v", *id, err)
			}
			if existing.Model == nil || existing.Model.Properties == nil {
				return fmt.Errorf("retrieving %s: model or properties was nil", *id)
			}
			payload := *existing.Model
			payload.Id = nil
			payload.Name = nil
			payload.Type = nil
			payload.SystemData = nil
			props := payload.Properties
			props.Status = nil
			props.ProvisioningState = nil
			props.PortalFqdn = nil
			if metadata.ResourceData.HasChange("tags") {
				payload.Tags = tags.Expand(model.Tags)
			}
			if metadata.ResourceData.HasChange("adoption_policy") {
				props.AdoptionPolicy = fleetmanagednamespaces.AdoptionPolicy(model.AdoptionPolicy)
			}
			if metadata.ResourceData.HasChange("delete_policy") {
				props.DeletePolicy = fleetmanagednamespaces.DeletePolicy(model.DeletePolicy)
			}
			if metadata.ResourceData.HasChanges("labels", "annotations", "default_network_policy", "default_resource_quota") {
				if props.ManagedNamespaceProperties == nil {
					props.ManagedNamespaceProperties = &fleetmanagednamespaces.ManagedNamespaceProperties{}
				}
				newProps := expandNamespace(model)
				if metadata.ResourceData.HasChange("labels") {
					labels := model.Labels
					if labels == nil {
						labels = map[string]string{}
					}
					props.ManagedNamespaceProperties.Labels = &labels
				}
				if metadata.ResourceData.HasChange("annotations") {
					annotations := model.Annotations
					if annotations == nil {
						annotations = map[string]string{}
					}
					props.ManagedNamespaceProperties.Annotations = &annotations
				}
				if metadata.ResourceData.HasChange("default_network_policy") {
					props.ManagedNamespaceProperties.DefaultNetworkPolicy = newProps.DefaultNetworkPolicy
				}
				if metadata.ResourceData.HasChange("default_resource_quota") {
					props.ManagedNamespaceProperties.DefaultResourceQuota = newProps.DefaultResourceQuota
				}
			}
			if metadata.ResourceData.HasChanges("placement_type", "placement_cluster_names", "placement_selector", "placement_toleration") {
				props.PropagationPolicy, err = expandPlacement(model.placement())
				if err != nil {
					return err
				}
			}
			if err := client.CreateOrUpdateThenPoll(ctx, *id, payload, fleetmanagednamespaces.DefaultCreateOrUpdateOperationOptions()); err != nil {
				return fmt.Errorf("updating %s: %+v", *id, err)
			}
			return nil
		},
	}
}

func (Resource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			id, err := fleetmanagednamespaces.ParseManagedNamespaceID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}
			client := containersclient.From(metadata.Client).FleetManagedNamespacesClient
			result, err := client.Get(ctx, *id)
			if err != nil {
				if response.WasNotFound(result.HttpResponse) {
					return metadata.MarkAsGone(*id)
				}
				return fmt.Errorf("retrieving %s: %+v", *id, err)
			}
			if result.Model == nil || result.Model.Properties == nil {
				return fmt.Errorf("retrieving %s: model or properties was nil", *id)
			}
			model := flatten(*id, result.Model)
			if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, id); err != nil {
				return fmt.Errorf("setting identity for %s: %+v", *id, err)
			}
			return metadata.Encode(&model)
		},
	}
}

func flatten(id fleetmanagednamespaces.ManagedNamespaceId, input *fleetmanagednamespaces.FleetManagedNamespace) Model {
	props := input.Properties
	model := Model{
		Name:                     id.ManagedNamespaceName,
		KubernetesFleetManagerId: commonids.NewKubernetesFleetID(id.SubscriptionId, id.ResourceGroupName, id.FleetName).ID(),
		Location:                 location.Normalize(input.Location),
		Tags:                     tags.Flatten(input.Tags),
		AdoptionPolicy:           string(props.AdoptionPolicy),
		DeletePolicy:             string(props.DeletePolicy),
	}
	placement := flattenPlacement(props.PropagationPolicy)
	model.PlacementType = placement.Type
	model.ClusterNames = placement.ClusterNames
	model.Selector = placement.Selector
	model.Toleration = placement.Toleration
	flattenNamespace(props.ManagedNamespaceProperties, &model)
	return model
}

func (Resource) Delete() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			id, err := fleetmanagednamespaces.ParseManagedNamespaceID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}
			client := containersclient.From(metadata.Client).FleetManagedNamespacesClient
			if err := client.DeleteThenPoll(ctx, *id, fleetmanagednamespaces.DefaultDeleteOperationOptions()); err != nil {
				return fmt.Errorf("deleting %s: %+v", *id, err)
			}
			return nil
		},
	}
}
