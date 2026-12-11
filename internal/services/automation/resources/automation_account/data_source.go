// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package automation_account

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/automation/2019-06-01/agentregistrationinformation"
	"github.com/hashicorp/go-azure-sdk/resource-manager/automation/2024-10-23/automationaccount"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	automationclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/automation/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Automation Account.",
		Read:        dataSourceAutomationAccountRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of the Automation Account.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"dsc_primary_access_key": {
					Description: "The Primary Access Key for the DSC Endpoint associated with this Automation Account.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"dsc_server_endpoint": {
					Description: "The DSC Server Endpoint associated with this Automation Account.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"dsc_secondary_access_key": {
					Description: "The Secondary Access Key for the DSC Endpoint associated with this Automation Account.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"encryption": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"user_assigned_identity_id": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},

							"key_vault_key_id": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},
						},
					},
				},

				"location": commonschema.LocationComputed(),

				"local_authentication_enabled": {
					Description: "Whether requests using non-AAD authentication are blocked.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"primary_key": {
					Description: "The Primary Access Key for the Automation Account.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"public_network_access_enabled": {
					Description: "Whether public network access is allowed for the Automation Account.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"secondary_key": {
					Description: "The Secondary Access Key for the Automation Account.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"identity": commonschema.SystemAssignedUserAssignedIdentityComputed(),

				"endpoint": {
					Description: "The Endpoint for this Automation Account.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"private_endpoint_connection": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},
							"id": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},
						},
					},
				},

				"hybrid_service_url": {
					Description: "The URL of automation hybrid service which is used for hybrid worker on-boarding With this Automation Account.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"sku_name": {
					Description: "The SKU of the account.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceAutomationAccountRead(d *pluginsdk.ResourceData, meta any) error {
	iclient := automationclient.From(meta).AgentRegistrationInfoClient
	client := automationclient.From(meta).AutomationAccount
	subscriptionId := account.From(meta).SubscriptionId

	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := automationaccount.NewAutomationAccountID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))
	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}
	d.SetId(id.ID())

	infoId := agentregistrationinformation.NewAutomationAccountID(id.SubscriptionId, id.ResourceGroupName, id.AutomationAccountName)
	infoResp, err := iclient.Get(ctx, infoId)
	if err != nil {
		return fmt.Errorf("retrieving Agent Registration Information for %s: %+v", id, err)
	}

	if model := resp.Model; model != nil {
		d.Set("location", location.Normalize(model.Location))
		flattenedIdentity, err := identity.FlattenSystemAndUserAssignedMap(model.Identity)
		if err != nil {
			return fmt.Errorf("flattening `identity`: %+v", err)
		}
		if err := d.Set("identity", flattenedIdentity); err != nil {
			return fmt.Errorf("setting `identity`: %+v", err)
		}

		if props := model.Properties; props != nil {
			d.Set("private_endpoint_connection", flattenPrivateEndpointConnectionsDataSource(props.PrivateEndpointConnections))
			d.Set("hybrid_service_url", props.AutomationHybridServiceURL)
			d.Set("local_authentication_enabled", !pointer.From(props.DisableLocalAuth))
			d.Set("public_network_access_enabled", pointer.From(props.PublicNetworkAccess))

			skuName := ""
			if sku := props.Sku; sku != nil {
				skuName = string(sku.Name)
			}
			d.Set("sku_name", skuName)

			if err := d.Set("encryption", flattenEncryption(props.Encryption)); err != nil {
				return fmt.Errorf("setting `encryption`: %+v", err)
			}
		}
		if err := tags.FlattenAndSet(d, model.Tags); err != nil {
			return err
		}
	}

	endpoint := ""
	primaryKey := ""
	secondaryKey := ""
	if model := infoResp.Model; model != nil {
		endpoint = pointer.From(model.Endpoint)
		if keys := model.Keys; keys != nil {
			primaryKey = pointer.From(keys.Primary)
			secondaryKey = pointer.From(keys.Secondary)
		}
	}
	d.Set("endpoint", endpoint)
	d.Set("primary_key", primaryKey)
	d.Set("secondary_key", secondaryKey)

	d.Set("dsc_server_endpoint", endpoint)
	d.Set("dsc_primary_access_key", primaryKey)
	d.Set("dsc_secondary_access_key", secondaryKey)

	return nil
}

func flattenPrivateEndpointConnectionsDataSource(input *[]automationaccount.PrivateEndpointConnection) []any {
	if input == nil {
		return []any{}
	}

	output := make([]any, 0)
	for _, item := range *input {
		output = append(output, map[string]any{
			"id":   pointer.From(item.Id),
			"name": pointer.From(item.Name),
		})
	}
	return output
}
