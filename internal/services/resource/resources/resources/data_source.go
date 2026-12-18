// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package resources

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/Azure/azure-sdk-for-go/services/resources/mgmt/2020-06-01/resources" //nolint:staticcheck
	"github.com/google/uuid"
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	resourceclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/resource/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about existing resources.",
		Read:        dataSourceResourcesRead,
		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of the Resource.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					Computed:    true, // azignore:AZS007 - pre-existing violation
				},
				"resource_group_name": {
					Description: "The name of the Resource Group where the Resources are located.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					Computed:    true, // azignore:AZS007 - pre-existing violation
				},
				"type": {
					Description: "The Resource Type of the Resources you want to list (e.g. `Microsoft.Network/virtualNetworks`). A resource type's name follows the format: `{resource-provider}/{resource-type}`. The resource type for a Key Vault is `Microsoft.KeyVault/vaults`. A full list of available Resource Providers can be found [here](https://learn.microsoft.com/azure/azure-resource-manager/azure-services-resource-providers). A full list of Resources Types can be found [here](https://learn.microsoft.com/azure/templates/#find-resources).",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					Computed:    true, // azignore:AZS007 - pre-existing violation
				},

				"required_tags": commonschema.Tags(),

				"resources": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The name of this Resource.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"id": {
								Description: "The ID of this Resource.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"resource_group_name": {
								Description: "The name of the Resource Group in which this Resource exists.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"type": {
								Description: "The type of this Resource. (e.g. `Microsoft.Network/virtualNetworks`).",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"location": commonschema.LocationComputed(),
							"tags":     commonschema.TagsDataSource(),
						},
					},
				},
			}
		}),
	}
}

func dataSourceResourcesRead(d *pluginsdk.ResourceData, meta any) error {
	client := resourceclient.From(meta).LegacyResourcesClient
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	resourceGroupName := d.Get("resource_group_name").(string)
	resourceName := d.Get("name").(string)
	resourceType := d.Get("type").(string)
	requiredTags := d.Get("required_tags").(map[string]any)

	if resourceGroupName == "" && resourceName == "" && resourceType == "" {
		return errors.New("at least one of `name`, `resource_group_name` or `type` must be specified")
	}

	var filter string

	if resourceName != "" {
		if strings.Contains(filter, "eq") {
			filter += " and "
		}
		v := fmt.Sprintf("name eq '%s'", resourceName)
		filter += v
	}

	if resourceType != "" {
		if strings.Contains(filter, "eq") {
			filter += " and "
		}
		v := fmt.Sprintf("resourceType eq '%s'", resourceType)
		filter += v
	}

	// Use List instead of listComplete because of bug in SDK: https://github.com/Azure/azure-sdk-for-go/issues/9510
	var resourcesResp resources.ListResultPage
	resources := make([]map[string]any, 0)
	if resourceGroupName != "" {
		resp, err := client.ListByResourceGroup(ctx, resourceGroupName, filter, "", nil)
		if err != nil {
			return fmt.Errorf("getting resources by resource group: %+v", err)
		}
		resourcesResp = resp
	} else {
		resp, err := client.List(ctx, filter, "", nil)
		if err != nil {
			return fmt.Errorf("getting resources: %+v", err)
		}
		resourcesResp = resp
	}

	resources = append(resources, filterResource(resourcesResp.Values(), requiredTags)...)
	for resourcesResp.Response().NextLink != nil && *resourcesResp.Response().NextLink != "" {
		if err := resourcesResp.NextWithContext(ctx); err != nil {
			return fmt.Errorf("loading Resource List: %+v", err)
		}
		resources = append(resources, filterResource(resourcesResp.Values(), requiredTags)...)
	}

	d.SetId("resource-" + uuid.New().String())
	if err := d.Set("resources", resources); err != nil {
		return fmt.Errorf("setting `resources`: %+v", err)
	}

	return nil
}

func filterResource(inputs []resources.GenericResourceExpanded, requiredTags map[string]any) []map[string]any {
	var result []map[string]any
	for _, res := range inputs {
		if res.ID == nil {
			continue
		}

		// currently its not supported to use tags filter with other filters
		// therefore we need to filter the resources manually.
		tagMatches := 0
		if res.Tags != nil {
			for requiredTagName, requiredTagVal := range requiredTags {
				for tagName, tagVal := range res.Tags {
					if requiredTagName == tagName && tagVal != nil && requiredTagVal == *tagVal {
						tagMatches++
					}
				}
			}
		}

		if tagMatches == len(requiredTags) {
			resName := pointer.From(res.Name)

			resID := pointer.From(res.ID)

			resResourceGroupName := ""
			if res.ID != nil {
				resourceObj, err := resourceids.ParseAzureResourceID(*res.ID)
				if err == nil {
					resResourceGroupName = resourceObj.ResourceGroup
				}
			}

			resType := pointer.From(res.Type)

			resLocation := ""
			if res.Location != nil {
				resLocation = location.NormalizeNilable(res.Location)
			}

			resTags := make(map[string]any)
			if res.Tags != nil {
				resTags = make(map[string]any, len(res.Tags))
				for key, value := range res.Tags {
					if value != nil {
						resTags[key] = *value
					}
				}
			}

			result = append(result, map[string]any{
				"name":                resName,
				"id":                  resID,
				"resource_group_name": resResourceGroupName,
				"type":                resType,
				"location":            resLocation,
				"tags":                resTags,
			})
		} else {
			log.Printf("[DEBUG] azurerm_resources - resources %q (id: %q) skipped as a required tag is not set or has the wrong value.", *res.Name, *res.ID)
		}
	}
	return result
}
