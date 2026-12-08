// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_auto_upgrade_profile

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-06-01/autoupgradeprofiles"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-06-01/fleetupdatestrategies"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	containersclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/kubernetesfleet"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

//go:generate go run ../../../../tools/generator-tests resourceidentity -properties "name" -compare-values "subscription_id:kubernetes_fleet_manager_id,resource_group_name:kubernetes_fleet_manager_id,fleet_name:kubernetes_fleet_manager_id"

type Resource struct{}

var _ sdk.ResourceWithUpdate = Resource{}
var _ sdk.ResourceWithIdentity = Resource{}

type Model struct {
	Name                     string `tfschema:"name"`
	KubernetesFleetManagerId string `tfschema:"kubernetes_fleet_manager_id"`
	Channel                  string `tfschema:"channel"`
	Disabled                 bool   `tfschema:"disabled"`
	LongTermSupportEnabled   bool   `tfschema:"long_term_support_enabled"`
	NodeImageSelection       string `tfschema:"node_image_selection"`
	TargetKubernetesVersion  string `tfschema:"target_kubernetes_version"`
	UpdateStrategyId         string `tfschema:"fleet_update_strategy_id"`
}

func (Resource) ResourceType() string { return "azurerm_kubernetes_fleet_auto_upgrade_profile" }
func (Resource) Description() string  { return "Manages a Kubernetes Fleet Auto Upgrade Profile." }
func (Resource) ModelObject() any     { return &Model{} }
func (Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return autoupgradeprofiles.ValidateAutoUpgradeProfileID
}

func (Resource) Identity() resourceids.ResourceId {
	return &autoupgradeprofiles.AutoUpgradeProfileId{}
}

func (Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of the auto upgrade profile.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},
		"kubernetes_fleet_manager_id": commonschema.ResourceIDReferenceRequiredForceNew(&commonids.KubernetesFleetId{}, "Kubernetes Fleet Manager"),
		"channel": {
			Description:  "The auto upgrade channel.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringInSlice(autoupgradeprofiles.PossibleValuesForUpgradeChannel(), false),
		},
		"disabled": {
			Description: "Whether automatic upgrades are disabled.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},
		"long_term_support_enabled": {
			Description: "Whether long-term support versions are eligible for upgrades.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},
		"node_image_selection": {
			Description:  "The node image selection type.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Default:      string(autoupgradeprofiles.AutoUpgradeNodeImageSelectionTypeLatest),
			ValidateFunc: validation.StringInSlice(autoupgradeprofiles.PossibleValuesForAutoUpgradeNodeImageSelectionType(), false),
		},
		"target_kubernetes_version": {
			Description:  "The target Kubernetes minor version for the TargetKubernetesVersion channel.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},
		"fleet_update_strategy_id": {
			Description:  "The ID of the Fleet Update Strategy used for generated update runs.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: fleetupdatestrategies.ValidateUpdateStrategyID,
		},
	}
}

func (Resource) Attributes() map[string]*pluginsdk.Schema { return map[string]*pluginsdk.Schema{} }

func (model Model) validate() error {
	if model.Channel == string(autoupgradeprofiles.UpgradeChannelTargetKubernetesVersion) && model.TargetKubernetesVersion == "" {
		return fmt.Errorf("target_kubernetes_version is required when channel is TargetKubernetesVersion")
	}
	if model.Channel != string(autoupgradeprofiles.UpgradeChannelTargetKubernetesVersion) && model.TargetKubernetesVersion != "" {
		return fmt.Errorf("target_kubernetes_version is only supported when channel is TargetKubernetesVersion")
	}
	return nil
}

func (model Model) properties() *autoupgradeprofiles.AutoUpgradeProfileProperties {
	return &autoupgradeprofiles.AutoUpgradeProfileProperties{
		Channel:         autoupgradeprofiles.UpgradeChannel(model.Channel),
		Disabled:        pointer.To(model.Disabled),
		LongTermSupport: pointer.To(model.LongTermSupportEnabled),
		NodeImageSelection: &autoupgradeprofiles.AutoUpgradeNodeImageSelection{
			Type: autoupgradeprofiles.AutoUpgradeNodeImageSelectionType(model.NodeImageSelection),
		},
		TargetKubernetesVersion: kubernetesfleet.OptionalString(model.TargetKubernetesVersion),
		UpdateStrategyId:        kubernetesfleet.OptionalString(model.UpdateStrategyId),
	}
}

func (r Resource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			var model Model
			if err := metadata.Decode(&model); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}
			if err := model.validate(); err != nil {
				return err
			}
			fleet, err := commonids.ParseKubernetesFleetID(model.KubernetesFleetManagerId)
			if err != nil {
				return err
			}
			id := autoupgradeprofiles.NewAutoUpgradeProfileID(fleet.SubscriptionId, fleet.ResourceGroupName, fleet.FleetName, model.Name)
			client := containersclient.From(metadata.Client).FleetAutoUpgradeProfilesClient
			if !features.From(metadata.Client).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
				existing, err := client.Get(ctx, id)
				if err != nil && !response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("checking for the presence of an existing %s: %+v", id, err)
				}
				if !response.WasNotFound(existing.HttpResponse) {
					return metadata.ResourceRequiresImport(r.ResourceType(), id)
				}
			}
			payload := autoupgradeprofiles.AutoUpgradeProfile{Properties: model.properties()}
			if err := client.CreateOrUpdateCallbackThenPoll(ctx, id, payload, autoupgradeprofiles.DefaultCreateOrUpdateOperationOptions(), metadata.SetIDAndIdentityCallback(&id)); err != nil {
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
			id, err := autoupgradeprofiles.ParseAutoUpgradeProfileID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}
			var model Model
			if err := metadata.Decode(&model); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}
			if err := model.validate(); err != nil {
				return err
			}
			client := containersclient.From(metadata.Client).FleetAutoUpgradeProfilesClient
			existing, err := client.Get(ctx, *id)
			if err != nil {
				return fmt.Errorf("retrieving %s: %+v", *id, err)
			}
			if existing.Model == nil || existing.Model.Properties == nil {
				return fmt.Errorf("retrieving %s: model or properties was nil", *id)
			}
			props := existing.Model.Properties
			updated := model.properties()
			if metadata.ResourceData.HasChange("channel") {
				props.Channel = updated.Channel
			}
			if metadata.ResourceData.HasChange("disabled") {
				props.Disabled = updated.Disabled
			}
			if metadata.ResourceData.HasChange("long_term_support_enabled") {
				props.LongTermSupport = updated.LongTermSupport
			}
			if metadata.ResourceData.HasChange("node_image_selection") {
				props.NodeImageSelection = updated.NodeImageSelection
			}
			if metadata.ResourceData.HasChange("target_kubernetes_version") {
				props.TargetKubernetesVersion = updated.TargetKubernetesVersion
			}
			if metadata.ResourceData.HasChange("fleet_update_strategy_id") {
				props.UpdateStrategyId = updated.UpdateStrategyId
			}
			props.AutoUpgradeProfileStatus = nil
			props.ProvisioningState = nil
			payload := autoupgradeprofiles.AutoUpgradeProfile{Properties: props}
			if err := client.CreateOrUpdateThenPoll(ctx, *id, payload, autoupgradeprofiles.DefaultCreateOrUpdateOperationOptions()); err != nil {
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
			id, err := autoupgradeprofiles.ParseAutoUpgradeProfileID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}
			client := containersclient.From(metadata.Client).FleetAutoUpgradeProfilesClient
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
			model := flatten(*id, result.Model.Properties)
			if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, id); err != nil {
				return fmt.Errorf("setting identity for %s: %+v", *id, err)
			}
			return metadata.Encode(&model)
		},
	}
}

func flatten(id autoupgradeprofiles.AutoUpgradeProfileId, props *autoupgradeprofiles.AutoUpgradeProfileProperties) Model {
	model := Model{
		Name:                     id.AutoUpgradeProfileName,
		KubernetesFleetManagerId: commonids.NewKubernetesFleetID(id.SubscriptionId, id.ResourceGroupName, id.FleetName).ID(),
		Channel:                  string(props.Channel),
		Disabled:                 pointer.From(props.Disabled),
		LongTermSupportEnabled:   pointer.From(props.LongTermSupport),
		TargetKubernetesVersion:  pointer.From(props.TargetKubernetesVersion),
		UpdateStrategyId:         pointer.From(props.UpdateStrategyId),
		NodeImageSelection:       string(autoupgradeprofiles.AutoUpgradeNodeImageSelectionTypeLatest),
	}
	if props.NodeImageSelection != nil {
		model.NodeImageSelection = string(props.NodeImageSelection.Type)
	}
	return model
}

func (Resource) Delete() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			id, err := autoupgradeprofiles.ParseAutoUpgradeProfileID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}
			client := containersclient.From(metadata.Client).FleetAutoUpgradeProfilesClient
			if err := client.DeleteThenPoll(ctx, *id, autoupgradeprofiles.DefaultDeleteOperationOptions()); err != nil {
				return fmt.Errorf("deleting %s: %+v", *id, err)
			}
			return nil
		},
	}
}
