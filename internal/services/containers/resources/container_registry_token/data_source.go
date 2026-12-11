// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package container_registry_token

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/containerregistry/2025-11-01/tokens"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	containersclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Container Registry token.",
		Read:        dataSourceContainerRegistryTokenRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Container Registry token.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.ContainerRegistryTokenName,
				},

				"container_registry_name": {
					Description:  "The Name of the Container Registry where the token exists.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.ContainerRegistryName,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"scope_map_id": {
					Description: "The Scope Map ID used by the token.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"enabled": {
					Description: "Whether this Token is enabled.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},
			}
		}),
	}
}

func dataSourceContainerRegistryTokenRead(d *pluginsdk.ResourceData, meta any) error {
	client := containersclient.From(meta).ContainerRegistryClient.Tokens
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForCreate(meta, d)
	defer cancel()

	id := tokens.NewTokenID(subscriptionId, d.Get("resource_group_name").(string), d.Get("container_registry_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.TokenName)
	d.Set("container_registry_name", id.RegistryName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		if props := model.Properties; props != nil {
			status := true
			if v := props.Status; v != nil && *v == tokens.TokenStatusDisabled {
				status = false
			}
			d.Set("enabled", status)

			d.Set("scope_map_id", pointer.From(props.ScopeMapId))
		}
	}

	return nil
}
