// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_manager

import (
	"context"
	"errors"
	"regexp"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"location": commonschema.Location(),
		"name": {
			Description: "The name of this Kubernetes Fleet Manager.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
		},
		"resource_group_name": commonschema.ResourceGroupName(),
		"hub_profile": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			ForceNew: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"agent_profile": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						// NOTE: O+C SDKv2 blocks cannot declare a static Default, and Azure always populates default hub agent settings (including a service-managed vm_size) when omitted.
						Computed: true,
						ForceNew: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"subnet_id": {
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ForceNew:     true,
									ValidateFunc: commonids.ValidateSubnetID,
									AtLeastOneOf: []string{"hub_profile.0.agent_profile.0.subnet_id", "hub_profile.0.agent_profile.0.virtual_machine_size"},
								},
								"virtual_machine_size": {
									Type:     pluginsdk.TypeString,
									Optional: true,
									// NOTE: O+C Azure assigns a service-managed default VM size that can vary by region/availability when omitted, so a static Default would cause drift or ForceNew replacement.
									Computed:     true,
									ForceNew:     true,
									ValidateFunc: validation.StringIsNotEmpty,
									AtLeastOneOf: []string{"hub_profile.0.agent_profile.0.subnet_id", "hub_profile.0.agent_profile.0.virtual_machine_size"},
								},
							},
						},
					},
					// Kept as a nested block because Fleet API 2025-03-01 adds enableVnetIntegration and subnetId to apiServerAccessProfile.
					"api_server_access_profile": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						// NOTE: O+C SDKv2 blocks cannot declare a static Default, and Azure always returns apiServerAccessProfile when omitted.
						Computed: true,
						ForceNew: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"private_cluster_enabled": {
									Type:     pluginsdk.TypeBool,
									Required: true,
									ForceNew: true,
								},
							},
						},
					},
					"dns_prefix": {
						Type:     pluginsdk.TypeString,
						Optional: true,
						// NOTE: O+C A static Default cannot be set because dns_prefix is user-chosen or empty (disallowed on private hubs) and must be preserved from Azure on import without forcing replacement.
						Computed: true,
						ForceNew: true,
						ValidateFunc: validation.All(
							validation.StringLenBetween(1, 54),
							validation.StringMatch(regexp.MustCompile(`^[a-zA-Z0-9]$|^[a-zA-Z0-9][a-zA-Z0-9-]{0,52}[a-zA-Z0-9]$`), "must match the pattern ^[a-zA-Z0-9]$|^[a-zA-Z0-9][a-zA-Z0-9-]{0,52}[a-zA-Z0-9]$"),
						),
					},
					"fqdn": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
					"kubernetes_version": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
					"portal_fqdn": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
				},
			},
		},
		"tags": commonschema.Tags(),
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}

func (r Resource) CustomizeDiff() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			if metadata.ResourceDiff == nil {
				return nil
			}

			rawConfig := metadata.ResourceDiff.GetRawConfig()
			if !rawConfig.IsKnown() || rawConfig.IsNull() {
				return nil
			}

			hubProfiles := rawConfig.GetAttr("hub_profile")
			if !hubProfiles.IsKnown() || hubProfiles.IsNull() || hubProfiles.LengthInt() == 0 {
				return nil
			}

			hubProfile := hubProfiles.AsValueSlice()[0]
			if !hubProfile.IsKnown() || hubProfile.IsNull() {
				return nil
			}

			accessProfiles := hubProfile.GetAttr("api_server_access_profile")
			if !accessProfiles.IsKnown() || accessProfiles.IsNull() || accessProfiles.LengthInt() == 0 {
				return nil
			}

			accessProfile := accessProfiles.AsValueSlice()[0]
			if !accessProfile.IsKnown() || accessProfile.IsNull() {
				return nil
			}

			privateClusterEnabled := accessProfile.GetAttr("private_cluster_enabled")
			if !privateClusterEnabled.IsKnown() || privateClusterEnabled.IsNull() || !privateClusterEnabled.True() {
				return nil
			}

			if dnsPrefix := hubProfile.GetAttr("dns_prefix"); dnsPrefix.IsKnown() && !dnsPrefix.IsNull() && dnsPrefix.AsString() != "" {
				return errors.New("`hub_profile.dns_prefix` cannot be set when `api_server_access_profile.private_cluster_enabled` is true")
			}

			if metadata.ResourceDiff.Id() != "" && !metadata.ResourceDiff.HasChange("hub_profile") {
				return nil
			}

			agentProfiles := hubProfile.GetAttr("agent_profile")
			if !agentProfiles.IsKnown() {
				return nil
			}

			if agentProfiles.IsNull() || agentProfiles.LengthInt() == 0 {
				return errors.New("`hub_profile.agent_profile.subnet_id` is required when creating a private Fleet hub")
			}

			agentProfile := agentProfiles.AsValueSlice()[0]
			if !agentProfile.IsKnown() || agentProfile.IsNull() {
				return nil
			}

			subnetId := agentProfile.GetAttr("subnet_id")
			if subnetId.IsKnown() && (subnetId.IsNull() || subnetId.AsString() == "") {
				return errors.New("`hub_profile.agent_profile.subnet_id` is required when creating a private Fleet hub")
			}

			return nil
		},
	}
}
