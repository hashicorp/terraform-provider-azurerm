// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/web/2023-12-01/webapps"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	appserviceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/appservice/client"
)

const (
	ServicePlanTypeAppPlan         = "app"
	ServicePlanTypeConsumption     = "consumption"
	ServicePlanTypeElastic         = "elastic"
	ServicePlanTypeFlexConsumption = "flexconsumption"
	ServicePlanTypeIsolated        = "isolated"
	ServicePlanTypePremium         = "premium"
	ServicePlanTypeWorkflow        = "workflow"
)

var AppServicePlanSkus = []string{
	"B1", "B2", "B3", // basic
	"S1", "S2", "S3", // standard
}

var FreeSkus = []string{
	"F1",
}

var SharedSkus = []string{
	"D1",
	"SHARED",
}

var ConsumptionSkus = []string{
	"Y1",
}

var PremiumSkus = []string{
	"P1v2", "P2v2", "P3v2", // Premium V2
	"P0v3", "P1v3", "P2v3", "P3v3", // Premium V3
	"P1mv3", "P2mv3", "P3mv3", "P4mv3", "P5mv3", // Premium V3 memory optimized
	"P0v4", "P1v4", "P2v4", "P3v4", // Premium V4
	"P1mv4", "P2mv4", "P3mv4", "P4mv4", "P5mv4", // Premium V4 memory optimized
}

var FlexConsumptionSkus = []string{
	"FC1",
}

var ElasticSkus = []string{
	"EP1", "EP2", "EP3",
}

var IsolatedSkus = []string{
	"I1", "I2", "I3", // Isolated V1 - ASEV2
	"I1v2", "I2v2", "I3v2", "I4v2", "I5v2", "I6v2", // Isolated v2 - ASEv3
	"I1mv2", "I2mv2", "I3mv2", "I4mv2", "I5mv2", // Isolated v2 - ASEv3 memory optimized
}

var WorkflowSkus = []string{
	"WS1", "WS2", "WS3",
}

// AllKnownServicePlanSkus returns a list of all supported known SKU names
func AllKnownServicePlanSkus() []string {
	allSkus := make([]string, 0)
	allSkus = append(allSkus, AppServicePlanSkus...)
	allSkus = append(allSkus, ConsumptionSkus...)
	allSkus = append(allSkus, ElasticSkus...)
	allSkus = append(allSkus, FlexConsumptionSkus...)
	allSkus = append(allSkus, FreeSkus...)
	allSkus = append(allSkus, IsolatedSkus...)
	allSkus = append(allSkus, PremiumSkus...)
	allSkus = append(allSkus, SharedSkus...)
	allSkus = append(allSkus, WorkflowSkus...)

	return allSkus
}

func PlanIsConsumption(input *string) bool {
	if input == nil {
		return false
	}
	for _, v := range ConsumptionSkus {
		if strings.EqualFold(*input, v) {
			return true
		}
	}

	return false
}

func PlanIsPremium(input string) bool {
	if input == "" {
		return false
	}
	for _, v := range PremiumSkus {
		if strings.EqualFold(input, v) {
			return true
		}
	}

	return false
}

func PlanIsFlexConsumption(input *string) bool {
	if input == nil {
		return false
	}
	for _, v := range FlexConsumptionSkus {
		if strings.EqualFold(*input, v) {
			return true
		}
	}

	return false
}

func PlanIsElastic(input *string) bool {
	if input == nil {
		return false
	}
	for _, v := range ElasticSkus {
		if strings.EqualFold(*input, v) {
			return true
		}
	}

	return false
}

func PlanIsIsolated(input *string) bool {
	if input == nil {
		return false
	}
	for _, v := range IsolatedSkus {
		if strings.EqualFold(*input, v) {
			return true
		}
	}

	return false
}

func PlanIsAppPlan(input *string) bool {
	if input == nil {
		return false
	}
	for _, v := range AppServicePlanSkus {
		if strings.EqualFold(*input, v) {
			return true
		}
	}

	return false
}

func PlanIsWorkflow(input *string) bool {
	if input == nil {
		return false
	}
	for _, v := range WorkflowSkus {
		if strings.EqualFold(*input, v) {
			return true
		}
	}

	return false
}

func PlanTypeFromSku(input string) string {
	if PlanIsPremium(input) {
		return ServicePlanTypePremium
	}

	if PlanIsWorkflow(&input) {
		return ServicePlanTypeWorkflow
	}

	if PlanIsConsumption(&input) {
		return ServicePlanTypeConsumption
	}

	if PlanIsFlexConsumption(&input) {
		return ServicePlanTypeFlexConsumption
	}

	if PlanIsElastic(&input) {
		return ServicePlanTypeElastic
	}

	if PlanIsIsolated(&input) {
		return ServicePlanTypeIsolated
	}

	if PlanIsAppPlan(&input) {
		return ServicePlanTypeAppPlan
	}

	return "unknown"
}

func PlanSupportsZoneBalancing(input string) bool {
	switch PlanTypeFromSku(input) {
	case ServicePlanTypePremium, ServicePlanTypeElastic, ServicePlanTypeWorkflow, ServicePlanTypeConsumption, ServicePlanTypeFlexConsumption, ServicePlanTypeIsolated:
		return true
	default:
		return false
	}
}

// ServicePlanInfoForApp returns the OS type and Service Plan SKU for a given App Service Resource
func ServicePlanInfoForApp(ctx context.Context, metadata sdk.ResourceMetaData, id commonids.AppServiceId) (osType *string, planSku *string, err error) {
	client := appserviceclient.From(metadata.Client).WebAppsClient
	servicePlanClient := appserviceclient.From(metadata.Client).ServicePlanClient

	site, err := client.Get(ctx, id)
	if err != nil {
		return nil, nil, fmt.Errorf("retrieving %s: %+v", id, err)
	}

	if site.Model == nil || site.Model.Properties == nil {
		return nil, nil, fmt.Errorf("retrieving %s: `model` or `properties` was nil", id)
	}
	props := *site.Model.Properties
	if props.ServerFarmId == nil {
		return nil, nil, fmt.Errorf("determining Service Plan ID for %s: `properties.serverFarmId` was nil", id)
	}
	servicePlanId, err := commonids.ParseAppServicePlanIDInsensitively(*props.ServerFarmId)
	if err != nil {
		return nil, nil, err
	}

	sp, err := servicePlanClient.Get(ctx, *servicePlanId)
	if err != nil {
		return nil, nil, fmt.Errorf("retrieving Service Plan for %s: %+v", id, err)
	}

	if sp.Model == nil || sp.Model.Kind == nil {
		return nil, nil, fmt.Errorf("retrieving Service Plan for %s: `model` or `kind` was nil", id)
	}

	osType = pointer.To("windows")
	if strings.Contains(strings.ToLower(*sp.Model.Kind), "linux") {
		osType = pointer.To("linux")
	}

	planSku = pointer.To("")
	if sku := sp.Model.Sku; sku != nil {
		planSku = sku.Name
	}

	return osType, planSku, nil
}

// ServicePlanInfoForAppSlot returns the OS type and Service Plan SKU for a given App Service Resource
func ServicePlanInfoForAppSlot(ctx context.Context, metadata sdk.ResourceMetaData, id webapps.SlotId) (osType *string, planSku *string, err error) {
	client := appserviceclient.From(metadata.Client).WebAppsClient
	servicePlanClient := appserviceclient.From(metadata.Client).ServicePlanClient

	site, err := client.GetSlot(ctx, id)
	if err != nil {
		return nil, nil, fmt.Errorf("retrieving %s: %+v", id, err)
	}

	if site.Model == nil || site.Model.Properties == nil {
		return nil, nil, fmt.Errorf("retrieving %s: `model` or `properties` was nil", id)
	}
	props := *site.Model.Properties
	if props.ServerFarmId == nil {
		return nil, nil, fmt.Errorf("determining Service Plan ID for %s: `properties.serverFarmId` was nil", id)
	}
	servicePlanId, err := commonids.ParseAppServicePlanIDInsensitively(*props.ServerFarmId)
	if err != nil {
		return nil, nil, err
	}

	sp, err := servicePlanClient.Get(ctx, *servicePlanId)
	if err != nil {
		return nil, nil, fmt.Errorf("retrieving Service Plan for %s: %+v", id, err)
	}

	if sp.Model == nil || sp.Model.Kind == nil {
		return nil, nil, fmt.Errorf("retrieving Service Plan for %s: `model` or `kind` was nil", id)
	}

	osType = pointer.To("windows")
	if strings.Contains(strings.ToLower(*sp.Model.Kind), "linux") {
		osType = pointer.To("linux")
	}

	planSku = pointer.To("")
	if sku := sp.Model.Sku; sku != nil {
		planSku = sku.Name
	}

	return osType, planSku, nil
}
