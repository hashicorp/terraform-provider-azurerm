// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_gates

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-06-01/gates"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	containersclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

var _ sdk.DataSource = DataSource{}

type DataSource struct{}

type Model struct {
	KubernetesFleetManagerId string `tfschema:"kubernetes_fleet_manager_id"`
	Filter                   string `tfschema:"filter"`
	Gates                    []Gate `tfschema:"gates"`
}

type Gate struct {
	Id                 string `tfschema:"id"`
	Name               string `tfschema:"name"`
	ResourceType       string `tfschema:"resource_type"`
	ETag               string `tfschema:"etag"`
	DisplayName        string `tfschema:"display_name"`
	GateType           string `tfschema:"gate_type"`
	State              string `tfschema:"state"`
	ProvisioningState  string `tfschema:"provisioning_state"`
	TargetId           string `tfschema:"target_id"`
	UpdateRunName      string `tfschema:"update_run_name"`
	Stage              string `tfschema:"stage"`
	Group              string `tfschema:"group"`
	Timing             string `tfschema:"timing"`
	CreatedAt          string `tfschema:"created_at"`
	CreatedBy          string `tfschema:"created_by"`
	CreatedByType      string `tfschema:"created_by_type"`
	LastModifiedAt     string `tfschema:"last_modified_at"`
	LastModifiedBy     string `tfschema:"last_modified_by"`
	LastModifiedByType string `tfschema:"last_modified_by_type"`
}

func (DataSource) ResourceType() string {
	return "azurerm_kubernetes_fleet_gates"
}

func (DataSource) Description() string {
	return "Use this data source to list the gates of a Kubernetes Fleet Manager."
}

func (DataSource) ModelObject() any {
	return &Model{}
}

func (DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"kubernetes_fleet_manager_id": commonschema.ResourceIDReferenceRequired(&commonids.KubernetesFleetId{}, "Kubernetes Fleet Manager"),

		"filter": {
			Description:  "The filter expression to pass to the Fleet gates API.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},
	}
}

func (DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"gates": {
			Description: "The gates returned by the Fleet gates API.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"id":                    computedString("The ID of the gate."),
					"name":                  computedString("The name of the gate."),
					"resource_type":         computedString("The Azure resource type of the gate."),
					"etag":                  computedString("The entity tag of the gate."),
					"display_name":          computedString("The display name of the gate."),
					"gate_type":             computedString("The type of the gate."),
					"state":                 computedString("The state of the gate."),
					"provisioning_state":    computedString("The provisioning state of the gate."),
					"target_id":             computedString("The ID of the resource controlled by the gate."),
					"update_run_name":       computedString("The name of the target update run."),
					"stage":                 computedString("The target update stage."),
					"group":                 computedString("The target update group."),
					"timing":                computedString("Whether the gate is before or after its target."),
					"created_at":            computedString("The time the gate was created."),
					"created_by":            computedString("The identity that created the gate."),
					"created_by_type":       computedString("The type of identity that created the gate."),
					"last_modified_at":      computedString("The time the gate was last modified."),
					"last_modified_by":      computedString("The identity that last modified the gate."),
					"last_modified_by_type": computedString("The type of identity that last modified the gate."),
				},
			},
		},
	}
}

func computedString(description string) *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Description: description,
		Type:        pluginsdk.TypeString,
		Computed:    true,
	}
}

func (DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			var state Model
			if err := metadata.Decode(&state); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			id, err := gates.ParseFleetID(state.KubernetesFleetManagerId)
			if err != nil {
				return err
			}

			options := gates.DefaultListByFleetOperationOptions()
			if state.Filter != "" {
				options.Filter = pointer.To(state.Filter)
			}
			client := containersclient.From(metadata.Client).FleetGatesClient
			result, err := client.ListByFleetComplete(ctx, *id, options)
			if err != nil {
				return fmt.Errorf("listing gates for %s: %+v", *id, err)
			}

			state.Gates = make([]Gate, 0, len(result.Items))
			for _, item := range result.Items {
				if item.Id == nil || *item.Id == "" || item.Properties == nil {
					return fmt.Errorf("listing gates for %s: gate ID or properties was missing", *id)
				}

				props := item.Properties
				gate := Gate{
					Id:                *item.Id,
					Name:              pointer.From(item.Name),
					ResourceType:      pointer.From(item.Type),
					ETag:              pointer.From(item.ETag),
					DisplayName:       pointer.From(props.DisplayName),
					GateType:          string(props.GateType),
					State:             string(props.State),
					ProvisioningState: pointer.FromEnum(props.ProvisioningState),
					TargetId:          props.Target.Id,
				}
				if target := props.Target.UpdateRunProperties; target != nil {
					gate.UpdateRunName = target.Name
					gate.Stage = pointer.From(target.Stage)
					gate.Group = pointer.From(target.Group)
					gate.Timing = string(target.Timing)
				}
				if systemData := item.SystemData; systemData != nil {
					gate.CreatedAt = systemData.CreatedAt
					gate.CreatedBy = systemData.CreatedBy
					gate.CreatedByType = systemData.CreatedByType
					gate.LastModifiedAt = systemData.LastModifiedAt
					gate.LastModifiedBy = systemData.LastModifiedBy
					gate.LastModifiedByType = systemData.LastModifiedbyType
				}
				state.Gates = append(state.Gates, gate)
			}
			sort.Slice(state.Gates, func(i, j int) bool {
				return state.Gates[i].Id < state.Gates[j].Id
			})

			metadata.SetID(id)
			return metadata.Encode(&state)
		},
	}
}
