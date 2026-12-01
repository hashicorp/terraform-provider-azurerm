// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/afddomains"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cdn/2026-10-01/routes"
	"github.com/hashicorp/go-azure-sdk/resource-manager/frontdoor/2025-03-01/webapplicationfirewallpolicies"
	"github.com/hashicorp/terraform-provider-azurerm/internal/locks"
	cdnclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cdn/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

var cdnFrontDoorCustomDomainResourceName = "azurerm_cdn_frontdoor_custom_domain"

func FlattenTransformSlice(input *[]webapplicationfirewallpolicies.TransformType) []any {
	result := make([]any, 0)
	if input == nil || len(*input) == 0 {
		return result
	}

	for _, item := range *input {
		result = append(result, string(item))
	}

	return result
}

func FlattenFrontendEndpointLinkSlice(input *[]webapplicationfirewallpolicies.FrontendEndpointLink) []any {
	result := make([]any, 0)
	if input == nil || len(*input) == 0 {
		return result
	}

	for _, item := range *input {
		if item.Id == nil {
			continue
		}

		result = append(result, *item.Id)
	}

	return result
}

func FrontDoorContentTypes() []string {
	return []string{
		"application/eot",
		"application/font",
		"application/font-sfnt",
		"application/javascript",
		"application/json",
		"application/opentype",
		"application/otf",
		"application/pkcs7-mime",
		"application/truetype",
		"application/ttf",
		"application/vnd.ms-fontobject",
		"application/xhtml+xml",
		"application/xml",
		"application/xml+rss",
		"application/x-font-opentype",
		"application/x-font-truetype",
		"application/x-font-ttf",
		"application/x-httpd-cgi",
		"application/x-mpegurl",
		"application/x-opentype",
		"application/x-otf",
		"application/x-perl",
		"application/x-ttf",
		"application/x-javascript",
		"font/eot",
		"font/ttf",
		"font/otf",
		"font/opentype",
		"image/svg+xml",
		"text/css",
		"text/csv",
		"text/html",
		"text/javascript",
		"text/js",
		"text/plain",
		"text/richtext",
		"text/tab-separated-values",
		"text/xml",
		"text/x-script",
		"text/x-component",
		"text/x-java-source",
	}
}

// Takes a Slice of strings and transforms it into a CSV formatted string.
func ExpandStringSliceToCsvFormat(input []any) *string {
	if len(input) == 0 {
		return nil
	}

	v := pluginsdk.ExpandStringSlice(input)
	csv := strings.Trim(fmt.Sprintf("[%s]", strings.Join(*v, ",")), "[]")

	return &csv
}

func ExpandCustomDomainActivatedResourceArray(input []any) *[]routes.ActivatedResourceReference {
	results := make([]routes.ActivatedResourceReference, 0)

	// NOTE: I have confirmed with the service team that this is required to be an explicit "nil" value, an empty
	// list will not work. I had to modify the SDK to allow for nil which in the API means disassociate the custom domains.
	if len(input) == 0 {
		return nil
	}

	for _, customDomain := range input {
		results = append(results, routes.ActivatedResourceReference{
			Id: pointer.To(customDomain.(string)),
		})
	}

	return &results
}

// Takes a CSV formatted string and transforms it into a Slice of strings.
func FlattenCsvToStringSlice(input *string) []any {
	results := make([]any, 0)
	if input == nil || len(*input) == 0 {
		return results
	}

	v := strings.SplitSeq(*input, ",")

	for s := range v {
		results = append(results, s)
	}

	return results
}

// determines if the slice contains the value case-insensitively
func SliceContainsString(input []any, value string) bool {
	if len(input) == 0 {
		return false
	}

	for _, key := range input {
		v := key.(string)
		if strings.EqualFold(v, value) {
			return true
		}
	}

	return false
}

// determines if the slice contains the value case-insensitively
func RouteSliceContains(input *[]routes.RouteId, value string) bool {
	if len(*input) == 0 || input == nil {
		return false
	}

	for _, key := range *input {
		v := key.ID()
		if strings.EqualFold(v, value) {
			return true
		}
	}

	return false
}

// returns the slice with the value removed case-insensitively
func SliceRemoveString(input []any, value string) []any {
	out := make([]any, 0)
	if len(input) == 0 {
		return out
	}

	for _, key := range input {
		v := key.(string)
		if strings.EqualFold(v, value) {
			continue
		}
		out = append(out, key)
	}

	return out
}

func GetRouteProperties(ctx context.Context, meta any, id *routes.RouteId, resourceName string) ([]any, *routes.RouteProperties, error) {
	client := cdnclient.From(meta).FrontDoorRoutesClient

	resp, err := client.Get(ctx, *id)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: retrieving %s: %+v", resourceName, id, err)
	}

	if resp.Model == nil {
		return nil, nil, fmt.Errorf("%s: retrieving %s: model was nil", resourceName, id)
	}

	if resp.Model.Properties == nil {
		return nil, nil, fmt.Errorf("%s: retrieving %s: properties was nil", resourceName, id)
	}
	props := resp.Model.Properties

	customDomains, err := FlattenCdnFrontDoorRouteCustomDomainActivatedResourceArray(props.CustomDomains)
	if err != nil {
		return nil, nil, err
	}

	return customDomains, props, nil
}

func RemoveCustomDomainAssociationFromRoutes(ctx context.Context, meta any, routes *[]routes.RouteId, customDomainID *afddomains.CustomDomainId) error {
	if routes != nil && len(*routes) != 0 {
		for _, route := range *routes {
			// lock the route resource for update...
			locks.ByID(route.ID())
			defer locks.UnlockByID(route.ID())

			// Check to see if the route still exists and grab its properties...
			// NOTE: cdnFrontDoorRouteResourceName is defined in the "cdn_frontdoor_route_disable_link_to_default_domain_resource" file
			// ignore the error because that could just mean that the route has already been deleted...
			customDomains, props, err := GetRouteProperties(ctx, meta, &route, cdnFrontDoorCustomDomainResourceName)
			if err == nil {
				// Check to make sure the custom domain is still associated with the route
				isAssociated := SliceContainsString(customDomains, customDomainID.ID())

				if isAssociated {
					// it is, now removed the association...
					newDomains := SliceRemoveString(customDomains, customDomainID.ID())
					if err := UpdateRouteAssociations(ctx, meta, &route, newDomains, props, customDomainID); err != nil {
						return err
					}
				}
			}
		}
	}

	return nil
}

func UpdateRouteAssociations(ctx context.Context, meta any, routeId *routes.RouteId, customDomains []any, props *routes.RouteProperties, customDomainID *afddomains.CustomDomainId) error {
	client := cdnclient.From(meta).FrontDoorRoutesClient

	updateParams := routes.RouteUpdateParameters{
		Properties: &routes.RouteUpdatePropertiesParameters{
			CustomDomains: ExpandCustomDomainActivatedResourceArray(customDomains),
		},
	}

	// NOTE: You must pull the Cache Configuration from the existing route else you will get a diff
	// because a nil value means disabled
	if props.CacheConfiguration != nil {
		updateParams.Properties.CacheConfiguration = props.CacheConfiguration
	}

	// NOTE: If there are no more custom domains associated with the route you must flip the
	// 'link to default domain' field to 'true' else the route will be in an invalid state...
	if len(customDomains) == 0 {
		updateParams.Properties.LinkToDefaultDomain = pointer.To(routes.LinkToDefaultDomainEnabled)
	}

	if err := client.UpdateThenPoll(ctx, *routeId, updateParams); err != nil {
		return fmt.Errorf("%s: updating the association with %s: %+v", *customDomainID, *routeId, err)
	}

	return nil
}

func ValidateRoutesCustomDomainProfile(customDomains []any, routeProfile string) error {
	wrongProfile := make([]string, 0)

	if len(customDomains) != 0 {
		// Verify all of the custom domains belong to the same profile as the route...
		for _, v := range customDomains {
			customDomain, err := afddomains.ParseCustomDomainID(v.(string))
			if err != nil {
				return err
			}

			if customDomain.ProfileName != routeProfile {
				wrongProfile = append(wrongProfile, customDomain.ID())
			}
		}

		if len(wrongProfile) > 0 {
			return fmt.Errorf("the following CDN FrontDoor Custom Domain(s) do not belong to the expected CDN FrontDoor Profile(Name: `%s`). Please remove the following CDN FrontDoor Custom Domain(s) from your CDN FrontDoor Route configuration block: %s", routeProfile, strings.Join(wrongProfile, ", "))
		}
	}

	return nil
}

// Validates that the CDN FrontDoor Custom Domain can be associated with the CDN FrontDoor Route
func ValidateCustomDomainRoutes(input *[]routes.RouteId, customDomainID *afddomains.CustomDomainId) error {
	if input == nil || len(*input) == 0 {
		return nil
	}

	// check for duplicates...
	if err := RouteSliceHasDuplicates(input, "CDN FrontDoor Route"); err != nil {
		return err
	}

	for i, route := range *input {
		// the route and custom domain profiles must match...
		if customDomainID.ProfileName != route.ProfileName {
			return fmt.Errorf("the CDN FrontDoor Custom Domain(Name: `%s`, Profile: `%s`) and the CDN FrontDoor Route(Name: `%s`, Profile: `%s`) must belong to the same CDN FrontDoor Profile", customDomainID.CustomDomainName, customDomainID.ProfileName, route.RouteName, route.ProfileName)
		}

		// validate all routes are using the same endpoint because a custom domain can not
		// be associated with routes that target two different endpoints...
		for t, v := range *input {
			if i == t {
				continue
			}

			if route.AfdEndpointName != v.AfdEndpointName {
				return fmt.Errorf("the CDN FrontDoor Route(Name: `%s`) and CDN FrontDoor Route(Name: `%s`) do not reference the same CDN FrontDoor Endpoint(Name: `%s`). All CDN FrontDoor Routes must reference the same CDN FrontDoor Endpoint `%s` to associate the CDN FrontDoor Custom Domain(Name: `%s`) with more than one CDN FrontDoor Route", route.RouteName, v.RouteName, route.AfdEndpointName, route.AfdEndpointName, customDomainID.CustomDomainName)
			}
		}
	}

	return nil
}

func RouteSliceHasDuplicates(input *[]routes.RouteId, resourceName string) error {
	k := make(map[string]bool)
	if input == nil || len(*input) == 0 {
		return nil
	}

	for _, route := range *input {
		if _, d := k[strings.ToLower(route.ID())]; !d {
			k[strings.ToLower(route.ID())] = true
		} else {
			return fmt.Errorf("duplicate %[1]s detected, please remove all duplicate entries for the %[1]s(ID: %q) from your configuration block", resourceName, route.ID())
		}
	}

	return nil
}

// Determines what CDN FrontDoor Routes need to be removed/disassociated from this CDN FrontDoor Custom Domain
func RouteDelta(oldRoutes *[]routes.RouteId, newRoutes *[]routes.RouteId) (*[]routes.RouteId, *[]routes.RouteId) {
	remove := make([]routes.RouteId, 0)
	shared := make([]routes.RouteId, 0)
	if newRoutes == nil || len(*newRoutes) == 0 {
		return oldRoutes, &shared
	}

	if oldRoutes == nil || len(*oldRoutes) == 0 {
		return &remove, &shared
	}

	// just find what old routes are not in the new route list...
	for _, oldRoute := range *oldRoutes {
		if !RouteSliceContains(newRoutes, oldRoute.ID()) {
			remove = append(remove, oldRoute)
		} else {
			shared = append(shared, oldRoute)
		}
	}

	return &remove, &shared
}

func ExpandRoutes(input []any) (*[]routes.RouteId, []any, error) {
	out := make([]routes.RouteId, 0)
	config := make([]any, 0)
	if len(input) == 0 || input == nil {
		return &out, config, nil
	}

	for _, v := range input {
		id, err := routes.ParseRouteID(v.(string))
		if err != nil {
			return nil, nil, err
		}

		out = append(out, *id)
		config = append(config, id.ID())
	}

	return &out, config, nil
}
