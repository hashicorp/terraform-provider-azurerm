// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package security_center_subscription_pricing

import (
	"errors"
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/security/2023-01-01/pricings"
	"github.com/hashicorp/terraform-provider-azurerm/helpers/tf"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/locks"
	securitycenterclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/securitycenter/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceSecurityCenterSubscriptionPricingCreate(d *pluginsdk.ResourceData, meta any) error {
	client := securitycenterclient.From(meta).PricingClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForCreate(meta, d)
	defer cancel()
	id := pricings.NewPricingID(subscriptionId, d.Get("resource_type").(string))

	// Lock on subscription ID to prevent concurrent pricing updates across different resource types,
	// as the API only allows one pricing update per subscription at a time.
	locks.ByID(commonids.NewSubscriptionID(id.SubscriptionId).ID())
	defer locks.UnlockByID(commonids.NewSubscriptionID(id.SubscriptionId).ID())

	pricing := pricings.Pricing{
		Properties: &pricings.PricingProperties{
			PricingTier: pricings.PricingTier(d.Get("tier").(string)),
		},
	}

	if !features.From(meta).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
		apiResponse, err := client.Get(ctx, id)
		if err != nil {
			if !response.WasNotFound(apiResponse.HttpResponse) {
				return fmt.Errorf("checking for presence of apiResponse %s: %+v", id, err)
			}
		}

		if err == nil && apiResponse.Model != nil && apiResponse.Model.Properties != nil && apiResponse.Model.Properties.PricingTier != pricings.PricingTierFree {
			return fmt.Errorf("the pricing tier of this subscription is not Free \r %+v", tf.ImportAsExistsError("azurerm_security_center_subscription_pricing", id.ID()))
		}
	}

	apiResponse, err := client.Get(ctx, id)
	if err != nil && !response.WasNotFound(apiResponse.HttpResponse) {
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	extensionsStatusFromBackend := make([]pricings.Extension, 0)
	if err == nil && apiResponse.Model != nil && apiResponse.Model.Properties != nil {
		if apiResponse.Model.Properties.Extensions != nil {
			extensionsStatusFromBackend = *apiResponse.Model.Properties.Extensions
		}
	}

	if vSub, okSub := d.GetOk("subplan"); okSub {
		pricing.Properties.SubPlan = pointer.To(vSub.(string))
	}

	// When the state file contains an `extension` with `additional_extension_properties`
	// But the tf config does not, `d.Get("extension")` will contain a zero element.
	// Tracked by https://github.com/hashicorp/terraform-plugin-sdk/issues/1248
	realCfgExtensions := make([]any, 0)
	for _, e := range d.Get("extension").(*pluginsdk.Set).List() {
		v := e.(map[string]any)
		if v["name"] != "" {
			realCfgExtensions = append(realCfgExtensions, e)
		}
	}

	// can not set any extension for free tier in the same request.
	if pricing.Properties.PricingTier == pricings.PricingTierStandard {
		pricing.Properties.Extensions = expandSecurityCenterSubscriptionPricingExtensions(realCfgExtensions, &extensionsStatusFromBackend)
	}

	if len(realCfgExtensions) > 0 && pricing.Properties.PricingTier == pricings.PricingTierFree {
		return errors.New("extensions cannot be enabled when using free tier")
	}

	updateResponse, err := updateSecurityCenterSubscriptionPricing(ctx, client, id, pricing)
	if err != nil {
		return fmt.Errorf("setting %s: %+v", id, err)
	}

	// the extensions from backend might vary after pricing tier changed.
	if updateResponse.Model != nil && updateResponse.Model.Properties != nil && updateResponse.Model.Properties.Extensions != nil {
		extensionsStatusFromBackend = *updateResponse.Model.Properties.Extensions
	}

	pricing.Properties.Extensions = expandSecurityCenterSubscriptionPricingExtensions(realCfgExtensions, &extensionsStatusFromBackend)

	if _, err := updateSecurityCenterSubscriptionPricing(ctx, client, id, pricing); err != nil {
		return fmt.Errorf("updating %s: %+v", id, err)
	}

	d.SetId(id.ID())
	return resourceSecurityCenterSubscriptionPricingRead(d, meta)
}

func expandSecurityCenterSubscriptionPricingExtensions(inputList []any, extensionsStatusFromBackend *[]pricings.Extension) *[]pricings.Extension {
	extensionStatuses := map[string]bool{}
	extensionProperties := make(map[string]any)

	outputList := make([]pricings.Extension, 0, len(inputList))
	if extensionsStatusFromBackend != nil {
		for _, backendExtension := range *extensionsStatusFromBackend {
			// set the default value to false, then turn on the extension that appear in the template
			extensionStatuses[backendExtension.Name] = false
			if backendExtension.AdditionalExtensionProperties != nil {
				extensionProperties[backendExtension.Name] = *backendExtension.AdditionalExtensionProperties
			}
		}
	}

	// set any extension in the template to be true
	for _, v := range inputList {
		input := v.(map[string]any)
		if input["name"] == "" {
			continue
		}
		extensionStatuses[input["name"].(string)] = true
		if vAdditional, ok := input["additional_extension_properties"]; ok {
			extensionProperties[input["name"].(string)] = &vAdditional
		}
	}

	for extensionName, toBeEnabled := range extensionStatuses {
		isEnabled := pricings.IsEnabledFalse
		if toBeEnabled {
			isEnabled = pricings.IsEnabledTrue
		}
		output := pricings.Extension{
			Name:      extensionName,
			IsEnabled: isEnabled,
		}

		// The service will return HTTP 500 if the payload contains extensionProperties and `IsEnabled==false`
		// `AdditionalProperties of Extension 'xxx' can't be updated while the extension is disabled (IsEnabled = False)`
		if vAdditional, ok := extensionProperties[extensionName]; ok && toBeEnabled {
			props, _ := vAdditional.(*any)
			p := (*props).(map[string]any)
			output.AdditionalExtensionProperties = pointer.To(p)
		}

		outputList = append(outputList, output)
	}

	return &outputList
}
