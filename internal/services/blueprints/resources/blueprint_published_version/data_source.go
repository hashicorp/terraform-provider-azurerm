// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package blueprint_published_version

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/blueprints/2018-11-01-preview/publishedblueprint"
	"github.com/hashicorp/terraform-provider-azurerm/helpers/azure"
	blueprintsclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/blueprints/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/managementgroup/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Blueprint Published Version.",
		Read:        dataSourceBlueprintPublishedVersionRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"blueprint_name": {
					Description:  "The name of the Blueprint Definition.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"scope_id": {
					Description: "The ID of the Management Group / Subscription where this Blueprint Definition is stored.",
					Type:        pluginsdk.TypeString,
					Required:    true,
					ValidateFunc: validation.Any(
						azure.ValidateResourceID,
						validate.ManagementGroupID,
					),
				},

				"version": {
					Description:  "The Version name of the Published Version of the Blueprint Definition.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				// Computed
				"description": {
					Description: "The description of the Blueprint Published Version.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"display_name": {
					Description: "The display name of the Blueprint Published Version.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"last_modified": {
					Type:     pluginsdk.TypeString,
					Computed: true,
				},

				"target_scope": {
					Description: "The target scope.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"time_created": {
					Type:     pluginsdk.TypeString,
					Computed: true,
				},

				"type": {
					Description: "The type of the Blueprint.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
			}
		}),
	}
}

func dataSourceBlueprintPublishedVersionRead(d *pluginsdk.ResourceData, meta any) error {
	client := blueprintsclient.From(meta).PublishedBlueprintsClient
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := publishedblueprint.NewScopedVersionID(d.Get("scope_id").(string), d.Get("blueprint_name").(string), d.Get("version").(string))

	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("the Published Blueprint Version %q not found: %+v", id.String(), err)
		}

		return fmt.Errorf("reading Published Blueprint Version (%q): %+v", id.String(), err)
	}

	d.SetId(id.ID())

	if m := resp.Model; m != nil {
		p := m.Properties

		d.Set("type", pointer.From(m.Type))
		d.Set("target_scope", pointer.From(p.TargetScope))
		d.Set("display_name", pointer.From(p.DisplayName))
		d.Set("description", pointer.From(p.Description))

		if s := p.Status; s != nil {
			d.Set("time_created", pointer.From(s.TimeCreated))
			d.Set("last_modified", pointer.From(s.LastModified))
		}
	}
	return nil
}
