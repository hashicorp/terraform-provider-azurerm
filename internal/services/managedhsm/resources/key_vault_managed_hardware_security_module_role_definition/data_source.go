// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package key_vault_managed_hardware_security_module_role_definition

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/authorization/2022-04-01/roledefinitions"
	"github.com/hashicorp/go-azure-sdk/resource-manager/keyvault/2026-02-01/managedhsms"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	managedhsmclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/managedhsm/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/managedhsm/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/jackofallops/kermit/sdk/keyvault/7.4/keyvault"
)

type KeyVaultMHSMRoleDefinitionDataSourceModel struct {
	ManagedHSMID      string       `tfschema:"managed_hsm_id"`
	Name              string       `tfschema:"name"`
	RoleName          string       `tfschema:"role_name"`
	Description       string       `tfschema:"description"`
	AssignableScopes  []string     `tfschema:"assignable_scopes"`
	Permission        []Permission `tfschema:"permission"`
	RoleType          string       `tfschema:"role_type"`
	ResourceManagerId string       `tfschema:"resource_manager_id"`
}

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

func (k DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name in UUID notation of this Key Vault Managed Hardware Security Module Role Definition.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.IsUUID,
		},

		"managed_hsm_id": {
			Description:  "The ID of the Key Vault Managed Hardware Security Module.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: managedhsms.ValidateManagedHSMID,
		},
	}
}

func (k DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"role_type": {
			Description: "The type of the Key Vault Managed Hardware Security Module Role Definition.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"role_name": {
			Description: "The display name of the Key Vault Managed Hardware Security Module Role Definition.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"resource_manager_id": {
			Description: "The ID of the Key Vault Managed Hardware Security Module Role Definition resource without base URL.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"description": {
			Description: "A text description of the Key Vault Managed Hardware Security Module Role Definition.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"assignable_scopes": {
			Description: "A list of assignable role scopes.",
			Type:        pluginsdk.TypeList,
			Computed:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},

		"permission": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"actions": {
						Description: "A list of action permission granted.",
						Type:        pluginsdk.TypeList,
						Computed:    true,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},

					"not_actions": {
						Description: "A list of action permission excluded (but not denied).",
						Type:        pluginsdk.TypeList,
						Computed:    true,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},

					"data_actions": {
						Description: "A list of data action permission granted.",
						Type:        pluginsdk.TypeList,
						Computed:    true,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},

					"not_data_actions": {
						Description: "A list of data action permission granted.",
						Type:        pluginsdk.TypeList,
						Computed:    true,
						Elem: &pluginsdk.Schema{
							Type: pluginsdk.TypeString,
						},
					},
				},
			},
		},
	}
}

func (k DataSource) ModelObject() any {
	return &KeyVaultMHSMRoleDefinitionDataSourceModel{}
}

func (k DataSource) ResourceType() string {
	return "azurerm_key_vault_managed_hardware_security_module_role_definition"
}

func (k DataSource) Description() string {
	return "Use this data source to access information about an existing Key Vault Managed Hardware Security Module Role Definition."
}

func (k DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := managedhsmclient.From(metadata.Client).DataPlaneRoleDefinitionsClient
			domainSuffix, ok := account.From(metadata.Client).Environment.ManagedHSM.DomainSuffix()
			if !ok {
				return fmt.Errorf("could not determine Managed HSM domain suffix for environment %q", account.From(metadata.Client).Environment.Name)
			}

			var config KeyVaultMHSMRoleDefinitionDataSourceModel
			if err := metadata.Decode(&config); err != nil {
				return err
			}

			var managedHsmId *managedhsms.ManagedHSMId
			var endpoint *parse.ManagedHSMDataPlaneEndpoint
			var err error
			if config.ManagedHSMID != "" {
				managedHsmId, err = managedhsms.ParseManagedHSMID(config.ManagedHSMID)
				if err != nil {
					return err
				}
				baseUri, err := managedhsmclient.From(metadata.Client).BaseUriForManagedHSM(ctx, *managedHsmId)
				if err != nil {
					return fmt.Errorf("determining the Data Plane Endpoint for %s: %+v", *managedHsmId, err)
				}
				if baseUri == nil {
					return fmt.Errorf("unable to determine the Data Plane Endpoint for %q", *managedHsmId)
				}
				endpoint, err = parse.ManagedHSMEndpoint(*baseUri, domainSuffix)
				if err != nil {
					return fmt.Errorf("parsing the Data Plane Endpoint %q: %+v", *endpoint, err)
				}
			}

			scope := keyvault.RoleScopeGlobal
			id := parse.NewManagedHSMDataPlaneRoleDefinitionID(endpoint.ManagedHSMName, endpoint.DomainSuffix, string(scope), config.Name)

			result, err := client.Get(ctx, id.BaseURI(), id.Scope, id.RoleDefinitionName)
			if err != nil {
				if response.WasNotFound(result.Response.Response) {
					return fmt.Errorf("%s was not found", id)
				}
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			if v := pointer.From(result.ID); v != "" {
				roleID, err := roledefinitions.ParseScopedRoleDefinitionIDInsensitively(v)
				if err != nil {
					return err
				}
				config.ResourceManagerId = roleID.ID()
			}

			if prop := result.RoleDefinitionProperties; prop != nil {
				config.Description = pointer.From(prop.Description)
				config.RoleType = string(prop.RoleType)
				config.RoleName = pointer.From(prop.RoleName)

				if prop.AssignableScopes != nil {
					config.AssignableScopes = make([]string, 0)
					for _, r := range *prop.AssignableScopes {
						config.AssignableScopes = append(config.AssignableScopes, string(r))
					}
				}

				config.Permission = flattenKeyVaultMHSMRolePermission(prop.Permissions)
			}

			metadata.SetID(id)
			return metadata.Encode(&config)
		},
	}
}
