// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package iothub

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	iothubclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/iothub/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/iothub/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/iothub/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tags"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
	devices "github.com/jackofallops/kermit/sdk/iothub/2022-04-30-preview/iothub" // azignore:AZG010 - package name does not match its path
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing IoTHub.",
		Read:        dataSourceIotHubRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of this IoTHub.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.IoTHubName,
				},
				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"hostname": {
					Description: "The Hostname of the IoTHub.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"identity": commonschema.SystemAssignedUserAssignedIdentityComputed(),

				"tags": commonschema.Tags(),
			}
		}),
	}
}

func dataSourceIotHubRead(d *pluginsdk.ResourceData, meta any) error {
	client := iothubclient.From(meta).ResourceClient
	subscriptionId := iothubclient.From(meta).ResourceClient.SubscriptionID
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := parse.NewIotHubID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id.ResourceGroup, id.Name)
	if err != nil {
		if response.WasNotFound(resp.Response.Response) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	identity, err := dataSourceFlattenIotHubIdentityDetails(resp.Identity)
	if err != nil {
		return fmt.Errorf("flattening `identity`: %+v", err)
	}
	if err := d.Set("identity", identity); err != nil {
		return fmt.Errorf("setting `identity`: %+v", err)
	}

	d.Set("name", id.Name)
	d.Set("resource_group_name", id.ResourceGroup)
	d.SetId(id.ID())

	if properties := resp.Properties; properties != nil {
		d.Set("hostname", properties.HostName)
	}

	return tags.FlattenAndSet(d, resp.Tags)
}

func dataSourceFlattenIotHubIdentityDetails(input *devices.ArmIdentity) (*[]any, error) {
	var transform *identity.SystemAndUserAssignedMap

	if input != nil {
		transform = &identity.SystemAndUserAssignedMap{
			Type:        identity.Type(input.Type),
			IdentityIds: make(map[string]identity.UserAssignedIdentityDetails),
		}

		if input.PrincipalID != nil {
			transform.PrincipalId = *input.PrincipalID
		}
		if input.TenantID != nil {
			transform.TenantId = *input.TenantID
		}
		for k, v := range input.UserAssignedIdentities {
			transform.IdentityIds[k] = identity.UserAssignedIdentityDetails{
				ClientId:    v.ClientID,
				PrincipalId: v.PrincipalID,
			}
		}
	}
	return identity.FlattenSystemAndUserAssignedMap(transform)
}
