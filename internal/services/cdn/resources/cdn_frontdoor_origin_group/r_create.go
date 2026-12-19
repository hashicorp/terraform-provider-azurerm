// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cdn_frontdoor_origin_group

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/afdorigingroups"
	"github.com/hashicorp/terraform-provider-azurerm/helpers/tf"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	cdnclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cdn/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceCdnFrontDoorOriginGroupCreate(d *pluginsdk.ResourceData, meta any) error {
	client := cdnclient.From(meta).FrontDoorOriginGroupsClient

	ctx, cancel := timeouts.ForCreate(meta, d)
	defer cancel()

	profile, err := afdorigingroups.ParseProfileID(d.Get("cdn_frontdoor_profile_id").(string))
	if err != nil {
		return err
	}

	id := afdorigingroups.NewOriginGroupID(profile.SubscriptionId, profile.ResourceGroupName, profile.ProfileName, d.Get("name").(string))

	if !features.From(meta).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
		existing, err := client.Get(ctx, id)
		if err != nil {
			if !response.WasNotFound(existing.HttpResponse) {
				return fmt.Errorf("checking for existing %s: %+v", id, err)
			}
		}

		if !response.WasNotFound(existing.HttpResponse) {
			return tf.ImportAsExistsError(azureCdnFrontDoorOriginGroupResourceName, id.ID())
		}
	}

	sessionAffinity := afdorigingroups.EnabledStateDisabled
	if d.Get("session_affinity_enabled").(bool) {
		sessionAffinity = afdorigingroups.EnabledStateEnabled
	}

	props := afdorigingroups.AFDOriginGroup{
		Properties: &afdorigingroups.AFDOriginGroupProperties{
			Authentication:        expandCdnFrontDoorOriginGroupAuthentication(d.Get("authentication").([]any)),
			HealthProbeSettings:   expandCdnFrontDoorOriginGroupHealthProbeParameters(d.Get("health_probe").([]any)),
			LoadBalancingSettings: expandCdnFrontDoorOriginGroupLoadBalancingSettingsParameters(d.Get("load_balancing").([]any)),
			SessionAffinityState:  pointer.To(sessionAffinity),
			TrafficRestorationTimeToHealedOrNewEndpointsInMinutes: pointer.To(int64(d.Get("restore_traffic_time_to_healed_or_new_endpoint_in_minutes").(int))),
		},
	}

	if err := client.CreateCallbackThenPoll(ctx, id, props, sdk.SetIDAndIdentityCallback(meta, &id, d)); err != nil {
		return fmt.Errorf("creating %s: %+v", id, err)
	}

	d.SetId(id.ID())

	if err := pluginsdk.SetResourceIdentityData(d, &id); err != nil {
		return err
	}

	return resourceCdnFrontDoorOriginGroupRead(d, meta)
}

func expandCdnFrontDoorOriginGroupHealthProbeParameters(input []any) *afdorigingroups.HealthProbeParameters {
	if len(input) == 0 || input[0] == nil {
		return nil
	}

	v := input[0].(map[string]any)

	return &afdorigingroups.HealthProbeParameters{
		ProbeIntervalInSeconds: pointer.To(int64(v["interval_in_seconds"].(int))),
		ProbePath:              pointer.To(v["path"].(string)),
		ProbeProtocol:          pointer.ToEnum[afdorigingroups.ProbeProtocol](v["protocol"].(string)),
		ProbeRequestType:       pointer.ToEnum[afdorigingroups.HealthProbeRequestType](v["request_type"].(string)),
	}
}

func expandCdnFrontDoorOriginGroupLoadBalancingSettingsParameters(input []any) *afdorigingroups.LoadBalancingSettingsParameters {
	if len(input) == 0 || input[0] == nil {
		return nil
	}

	v := input[0].(map[string]any)

	return &afdorigingroups.LoadBalancingSettingsParameters{
		AdditionalLatencyInMilliseconds: pointer.To(int64(v["additional_latency_in_milliseconds"].(int))),
		SampleSize:                      pointer.To(int64(v["sample_size"].(int))),
		SuccessfulSamplesRequired:       pointer.To(int64(v["successful_samples_required"].(int))),
	}
}

func expandCdnFrontDoorOriginGroupAuthentication(input []any) *afdorigingroups.OriginAuthenticationProperties {
	if len(input) == 0 || input[0] == nil {
		return nil
	}

	v := input[0].(map[string]any)

	result := &afdorigingroups.OriginAuthenticationProperties{
		Scope: pointer.To(v["scope"].(string)),
		Type:  pointer.ToEnum[afdorigingroups.OriginAuthenticationType](v["type"].(string)),
	}

	if userAssignedIdentityId := v["user_assigned_identity_id"].(string); userAssignedIdentityId != "" {
		result.UserAssignedIdentity = &afdorigingroups.ResourceReference{
			Id: pointer.To(userAssignedIdentityId),
		}
	}

	return result
}
