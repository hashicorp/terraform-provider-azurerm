// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitive_account

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/keyvault"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/cognitive/2026-03-01/cognitiveservicesaccounts"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	cognitiveclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/cognitive/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Cognitive Services Account.",
		Read:        dataSourceCognitiveAccountRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of the Cognitive Services Account.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"custom_question_answering_search_service_id": {
					Description: "The ID of the Search Service.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"custom_subdomain_name": {
					Description: "The subdomain name used for Entra ID token-based authentication.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"customer_managed_key": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"key_vault_key_id": {
								Description: "The ID of the Key Vault Key which is used to encrypt the data in this Cognitive Services Account.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"identity_client_id": {
								Description: "The Client ID of the User Assigned Identity that has access to the key.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"dynamic_throttling_enabled": {
					Description: "Whether dynamic throttling is enabled for this Cognitive Services Account.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"endpoint": {
					Description: "The endpoint of the Cognitive Services Account.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"fqdns": {
					Description: "List of FQDNs allowed for the Cognitive Services Account.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"identity": commonschema.SystemAssignedUserAssignedIdentityComputed(),

				"kind": {
					Description: "The type of the Cognitive Services Account.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"local_auth_enabled": {
					Description: "Whether local authentication methods are enabled for the Cognitive Services Account.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"metrics_advisor_aad_client_id": {
					Description: "The Microsoft Entra Application (client) ID.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"metrics_advisor_aad_tenant_id": {
					Description: "The Microsoft Entra Tenant ID.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"metrics_advisor_super_user_name": {
					Description: "The super user of Metrics Advisor.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"metrics_advisor_website_name": {
					Description: "The website name of Metrics Advisor.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"network_acls": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"default_action": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},

							"ip_rules": {
								Description: "One or more IP Addresses, or CIDR Blocks that can access the Cognitive Services Account.",
								Type:        pluginsdk.TypeList,
								Computed:    true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
								},
							},

							"virtual_network_rules": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"subnet_id": {
											Description: "The ID of the subnet which can access this Cognitive Services Account.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},

										"ignore_missing_vnet_service_endpoint": {
											Description: "Whether missing VNet service endpoint is ignored.",
											Type:        pluginsdk.TypeBool,
											Computed:    true,
										},
									},
								},
							},

							"bypass": {
								Description: "Whether trusted Azure Services are allowed to access the service.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"network_injection": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"scenario": {
								Description: "The feature that network injection is applied to.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"subnet_id": {
								Description: "The ID of the subnet which the Agent Client is injected into.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"outbound_network_access_restricted": {
					Description: "Whether outbound network access is restricted for the Cognitive Services Account.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"primary_access_key": {
					Description: "The primary access key of the Cognitive Services Account.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"project_management_enabled": {
					Description: "Whether project management is enabled.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"public_network_access_enabled": {
					Description: "Whether public network access is allowed for the Cognitive Services Account.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"qna_runtime_endpoint": {
					Description: "The link to the QNA runtime.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"secondary_access_key": {
					Description: "The secondary access key of the Cognitive Services Account.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"sku_name": {
					Description: "The SKU name of the Cognitive Services Account.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"storage": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"storage_account_id": {
								Description: "The ID of the Storage Account resource associated with this Cognitive Services Account.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"identity_client_id": {
								Description: "The client ID of the Managed Identity associated with the storage resource.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"tags": commonschema.Tags(),
			}
		}),
	}
}

func dataSourceCognitiveAccountRead(d *pluginsdk.ResourceData, meta any) error {
	client := cognitiveclient.From(meta).AccountsClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := cognitiveservicesaccounts.NewAccountID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))
	resp, err := client.AccountsGet(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	if model := resp.Model; model != nil {
		d.Set("location", location.NormalizeNilable(model.Location))
		d.Set("kind", model.Kind)

		if sku := model.Sku; sku != nil {
			d.Set("sku_name", sku.Name)
		}

		if props := model.Properties; props != nil {
			if apiProps := props.ApiProperties; apiProps != nil {
				d.Set("custom_question_answering_search_service_id", pointer.From(apiProps.QnaAzureSearchEndpointId))
				d.Set("metrics_advisor_aad_client_id", pointer.From(apiProps.AadClientId))
				d.Set("metrics_advisor_aad_tenant_id", pointer.From(apiProps.AadTenantId))
				d.Set("metrics_advisor_super_user_name", pointer.From(apiProps.SuperUser))
				d.Set("metrics_advisor_website_name", pointer.From(apiProps.WebsiteName))
				d.Set("qna_runtime_endpoint", pointer.From(apiProps.QnaRuntimeEndpoint))
			}

			d.Set("custom_subdomain_name", pointer.From(props.CustomSubDomainName))

			customerManagedKey, err := flattenCognitiveAccountDataSourceCustomerManagedKey(props.Encryption)
			if err != nil {
				return err
			}

			if err := d.Set("customer_managed_key", customerManagedKey); err != nil {
				return fmt.Errorf("setting `customer_managed_key`: %+v", err)
			}

			d.Set("endpoint", pointer.From(props.Endpoint))
			d.Set("dynamic_throttling_enabled", pointer.From(props.DynamicThrottlingEnabled))
			d.Set("fqdns", pointer.From(props.AllowedFqdnList))

			localAuthEnabled := !pointer.From(props.DisableLocalAuth)
			d.Set("local_auth_enabled", localAuthEnabled)

			if err := d.Set("network_acls", flattenCognitiveAccountDataSourceNetworkAcls(props.NetworkAcls)); err != nil {
				return fmt.Errorf("setting `network_acls` for %s: %+v", id, err)
			}

			networkInjection, err := flattenCognitiveAccountDataSourceNetworkInjection(props.NetworkInjections)
			if err != nil {
				return err
			}

			if err := d.Set("network_injection", networkInjection); err != nil {
				return fmt.Errorf("setting `network_injection`: %+v", err)
			}

			d.Set("outbound_network_access_restricted", pointer.From(props.RestrictOutboundNetworkAccess))
			d.Set("project_management_enabled", pointer.From(props.AllowProjectManagement))
			d.Set("public_network_access_enabled", pointer.From(props.PublicNetworkAccess) == cognitiveservicesaccounts.PublicNetworkAccessEnabled)

			if err := d.Set("storage", flattenCognitiveAccountDataSourceStorage(props.UserOwnedStorage)); err != nil {
				return fmt.Errorf("setting `storage` for %s: %+v", id, err)
			}

			if localAuthEnabled {
				keys, err := client.AccountsListKeys(ctx, id)
				if err != nil {
					return fmt.Errorf("listing the Keys for %s: %+v", id, err)
				}

				if model := keys.Model; model != nil {
					d.Set("primary_access_key", pointer.From(model.Key1))
					d.Set("secondary_access_key", pointer.From(model.Key2))
				}
			}
		}

		flattenedIdentity, err := identity.FlattenSystemAndUserAssignedMap(model.Identity)
		if err != nil {
			return fmt.Errorf("flattening `identity`: %+v", err)
		}
		if err := d.Set("identity", flattenedIdentity); err != nil {
			return fmt.Errorf("setting `identity`: %+v", err)
		}

		return tags.FlattenAndSet(d, model.Tags)
	}
	return nil
}

func flattenCognitiveAccountDataSourceNetworkAcls(input *cognitiveservicesaccounts.NetworkRuleSet) []any {
	if input == nil {
		return []any{}
	}

	ipRules := make([]any, 0)
	if input.IPRules != nil {
		for _, v := range *input.IPRules {
			ipRules = append(ipRules, v.Value)
		}
	}

	virtualNetworkRules := make([]any, 0)
	if input.VirtualNetworkRules != nil {
		for _, v := range *input.VirtualNetworkRules {
			id := v.Id
			subnetId, err := commonids.ParseSubnetIDInsensitively(v.Id)
			if err == nil {
				id = subnetId.ID()
			}

			virtualNetworkRules = append(virtualNetworkRules, map[string]any{
				"subnet_id":                            id,
				"ignore_missing_vnet_service_endpoint": pointer.From(v.IgnoreMissingVnetServiceEndpoint),
			})
		}
	}

	return []any{map[string]any{
		"bypass":                input.Bypass,
		"default_action":        input.DefaultAction,
		"ip_rules":              ipRules,
		"virtual_network_rules": virtualNetworkRules,
	}}
}

func flattenCognitiveAccountDataSourceCustomerManagedKey(input *cognitiveservicesaccounts.Encryption) ([]any, error) {
	if input == nil || pointer.From(input.KeySource) == cognitiveservicesaccounts.KeySourceMicrosoftPointCognitiveServices {
		return []any{}, nil
	}

	var keyId string
	var identityClientId string
	if props := input.KeyVaultProperties; props != nil {
		keyVaultKeyId, err := keyvault.NewNestedItemID(pointer.From(props.KeyVaultUri), keyvault.NestedItemTypeKey, pointer.From(props.KeyName), pointer.From(props.KeyVersion))
		if err != nil {
			return nil, fmt.Errorf("parsing `key_vault_key_id`: %+v", err)
		}
		keyId = keyVaultKeyId.ID()
		if props.IdentityClientId != nil {
			identityClientId = *props.IdentityClientId
		}
	}

	return []any{
		map[string]any{
			"key_vault_key_id":   keyId,
			"identity_client_id": identityClientId,
		},
	}, nil
}

func flattenCognitiveAccountDataSourceStorage(input *[]cognitiveservicesaccounts.UserOwnedStorage) []any {
	if input == nil {
		return []any{}
	}
	results := make([]any, 0)
	for _, v := range *input {
		value := make(map[string]any)
		if v.ResourceId != nil {
			value["storage_account_id"] = *v.ResourceId
		}
		if v.IdentityClientId != nil {
			value["identity_client_id"] = *v.IdentityClientId
		}
		results = append(results, value)
	}
	return results
}

func flattenCognitiveAccountDataSourceNetworkInjection(input *[]cognitiveservicesaccounts.NetworkInjection) ([]any, error) {
	if input == nil {
		return []any{}, nil
	}

	results := make([]any, 0)
	for _, v := range *input {
		var subnetId string
		if v.SubnetArmId != nil {
			subnet, err := commonids.ParseSubnetIDInsensitively(*v.SubnetArmId)
			if err != nil {
				return nil, err
			}
			subnetId = subnet.ID()
		}

		results = append(results, map[string]any{
			"scenario":  v.Scenario,
			"subnet_id": subnetId,
		})
	}

	return results, nil
}
