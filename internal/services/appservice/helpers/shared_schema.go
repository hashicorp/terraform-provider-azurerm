// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"strings"
	"sync"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/web/2023-12-01/webapps"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/appservice/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/ctyhelpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

type IpRestriction struct {
	IpAddress    string                 `tfschema:"ip_address"`
	ServiceTag   string                 `tfschema:"service_tag"`
	VnetSubnetId string                 `tfschema:"virtual_network_subnet_id"`
	Name         string                 `tfschema:"name"`
	Priority     int64                  `tfschema:"priority"`
	Action       string                 `tfschema:"action"`
	Headers      []IpRestrictionHeaders `tfschema:"headers"`
	Description  string                 `tfschema:"description"`
}

type IpRestrictionHeaders struct {
	XForwardedHost []string `tfschema:"x_forwarded_host"`
	XForwardedFor  []string `tfschema:"x_forwarded_for"`
	XAzureFDID     []string `tfschema:"x_azure_fdid"`
	XFDHealthProbe []string `tfschema:"x_fd_health_probe"`
}

func (v IpRestriction) Validate() error {
	hasIpAddress := v.IpAddress != ""
	hasServiceTag := v.ServiceTag != ""
	hasVnetSubnetId := v.VnetSubnetId != ""

	if (hasIpAddress && hasServiceTag) || (hasIpAddress && hasVnetSubnetId) || (hasServiceTag && hasVnetSubnetId) {
		return errors.New("only one of `ip_address`, `service_tag`, or `virtual_network_subnet_id` can be specified")
	}

	if !hasIpAddress && !hasServiceTag && !hasVnetSubnetId {
		return errors.New("one of `ip_address`, `service_tag`, or `virtual_network_subnet_id` must be specified")
	}

	return nil
}

var IpRestrictionSchema = shared(func() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"ip_address": {
					Description:  "The CIDR notation of the IP or IP Range to match. For example: `10.0.0.0/24` or `192.168.10.1/32` or `fe80::/64` or `13.107.6.152/31,13.107.128.0/22`.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validate.IsIpOrCIDRRangeList,
				},

				"service_tag": {
					Description:  "The Service Tag used for this IP Restriction.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"virtual_network_subnet_id": {
					Description:  "The Virtual Network Subnet ID used for this IP Restriction.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: commonids.ValidateSubnetID,
				},

				"name": {
					Description:  "The name which should be used for this `ip_restriction`.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Computed:     true, // azignore:AZS007 - pre-existing violation
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"priority": {
					Description:  "The priority value of this `ip_restriction`.",
					Type:         pluginsdk.TypeInt,
					Optional:     true,
					Default:      65000,
					ValidateFunc: validation.IntBetween(1, math.MaxInt32),
				},

				"action": {
					Description: "The action to take.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					Default:     "Allow",
					ValidateFunc: validation.StringInSlice([]string{
						"Allow",
						"Deny",
					}, false),
				},

				"headers": IpRestrictionHeadersSchema(),

				"description": {
					Description:  "The description of the IP restriction rule.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},
			},
		},
	}
})

var IpRestrictionSchemaComputed = shared(func() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Computed: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"ip_address": {
					Description: "The CIDR notation of the IP or IP Range to match.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"service_tag": {
					Description: "The Service Tag used for this IP Restriction.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"virtual_network_subnet_id": {
					Description: "The Virtual Network Subnet ID used for this IP Restriction.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"name": {
					Description: "The name used for this `ip_restriction`.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"priority": {
					Description: "The priority value of this `ip_restriction`.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"action": {
					Description: "The action to take.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"headers": IpRestrictionHeadersSchemaComputed(),

				"description": {
					Description: "The description of the IP restriction rule.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
			},
		},
	}
})

func IpRestrictionHeadersSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:       pluginsdk.TypeList,
		Optional:   true,
		MaxItems:   1,
		ConfigMode: pluginsdk.SchemaConfigModeAttr,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"x_forwarded_host": {
					Description: "A list of Hosts for which matching should be applied.",
					Type:        pluginsdk.TypeList,
					Optional:    true,
					MaxItems:    8,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"x_forwarded_for": {
					Description: "A list of addresses for which matching should be applied. Omitting this value means allow any.",
					Type:        pluginsdk.TypeList,
					Optional:    true,
					MaxItems:    8,
					Elem: &pluginsdk.Schema{
						Type:         pluginsdk.TypeString,
						ValidateFunc: validation.IsCIDR,
					},
				},

				"x_azure_fdid": { // Front Door ID (UUID)
					Description: "A list of Azure Front Door IDs.",
					Type:        pluginsdk.TypeList,
					Optional:    true,
					MaxItems:    8,
					Elem: &pluginsdk.Schema{
						Type:         pluginsdk.TypeString,
						ValidateFunc: validation.IsUUID,
					},
				},

				"x_fd_health_probe": { // 1 or absent
					Type:     pluginsdk.TypeList,
					Optional: true,
					MaxItems: 1,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
						ValidateFunc: validation.StringInSlice([]string{
							"1",
						}, false),
					},
				},
			},
		},
	}
}

func IpRestrictionHeadersSchemaComputed() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Computed: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"x_forwarded_host": {
					Description: "The list of Hosts for which matching will be applied.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"x_forwarded_for": {
					Description: "The list of addresses for which matching is applied.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"x_azure_fdid": { // Front Door ID (UUID)
					Description: "The list of Azure Front Door IDs.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"x_fd_health_probe": { // 1 or absent
					Description: "Whether a Front Door Health Probe is expected.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},
			},
		},
	}
}

type CorsSetting struct {
	AllowedOrigins     []string `tfschema:"allowed_origins"`
	SupportCredentials bool     `tfschema:"support_credentials"`
}

var CorsSettingsSchema = shared(func() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 1,
		DiffSuppressFunc: func(k, _, _ string, d *pluginsdk.ResourceData) bool {
			stateCors, planCors := d.GetChange("site_config.0.cors")
			if stateCors == nil || planCors == nil {
				return false
			}
			stateAttrs := stateCors.([]any)
			planAttrs := planCors.([]any)

			// Fixes https://github.com/hashicorp/terraform-provider-azurerm/issues/22879
			// If the plan wants to set default values and the state is empty; suppress diff
			if len(stateAttrs) == 0 && len(planAttrs) > 0 && planAttrs[0] != nil {
				planAttr := planAttrs[0].(map[string]any)

				newAllowedOrigins, ok := planAttr["allowed_origins"].(*pluginsdk.Set)
				if !ok {
					return false
				}

				newSupportCreds, ok := planAttr["support_credentials"].(bool)
				if !ok {
					return false
				}

				if newAllowedOrigins.Len() == 0 && !newSupportCreds {
					return true
				}
			}

			return false
		},
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"allowed_origins": {
					Description: "A list of origins that should be allowed to make cross-origin calls.",
					Type:        pluginsdk.TypeSet,
					Optional:    true,
					MinItems:    1,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"support_credentials": {
					Description: "Whether credentials are allowed in CORS requests.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},
			},
		},
	}
})

var CorsSettingsSchemaComputed = shared(func() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Computed: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"allowed_origins": {
					Description: "The list of origins that are allowed to make cross-origin calls.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"support_credentials": {
					Description: "Whether credentials are allowed in CORS requests.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},
			},
		},
	}
})

func FlattenCorsSettings(input *webapps.CorsSettings) []CorsSetting {
	if input == nil {
		return []CorsSetting{}
	}

	cors := *input
	if len(pointer.From(cors.AllowedOrigins)) == 0 && !pointer.From(cors.SupportCredentials) {
		return []CorsSetting{}
	}

	return []CorsSetting{{
		SupportCredentials: pointer.From(cors.SupportCredentials),
		AllowedOrigins:     pointer.From(cors.AllowedOrigins),
	}}
}

func ExpandCorsSettings(input []CorsSetting) *webapps.CorsSettings {
	if len(input) != 1 {
		return &webapps.CorsSettings{}
	}
	cors := input[0]

	return &webapps.CorsSettings{
		AllowedOrigins:     pointer.To(cors.AllowedOrigins),
		SupportCredentials: pointer.To(cors.SupportCredentials),
	}
}

type SiteCredential struct {
	Username string `tfschema:"name"`
	Password string `tfschema:"password"`
}

type SiteCredentialLogicApp struct {
	Username string `tfschema:"username"`
	Password string `tfschema:"password"`
}

var SiteCredentialSchema = shared(func() *pluginsdk.Schema { // TODO - This can apparently be disabled as a security option for the service?
	return &pluginsdk.Schema{
		Type:      pluginsdk.TypeList,
		Computed:  true,
		Sensitive: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"name": {
					Description: "The Site Credentials Username used for publishing.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"password": {
					Description: "The Site Credentials Password used for publishing.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},
			},
		},
	}
})

type AuthSettings struct {
	Enabled                     bool                    `tfschema:"enabled"`
	AdditionalLoginParameters   map[string]string       `tfschema:"additional_login_parameters"`
	AllowedExternalRedirectURLs []string                `tfschema:"allowed_external_redirect_urls"`
	DefaultProvider             string                  `tfschema:"default_provider"`
	Issuer                      string                  `tfschema:"issuer"`
	RuntimeVersion              string                  `tfschema:"runtime_version"`
	TokenRefreshExtensionHours  float64                 `tfschema:"token_refresh_extension_hours"`
	TokenStoreEnabled           bool                    `tfschema:"token_store_enabled"`
	UnauthenticatedClientAction string                  `tfschema:"unauthenticated_client_action"`
	AzureActiveDirectoryAuth    []AadAuthSettings       `tfschema:"active_directory"`
	FacebookAuth                []FacebookAuthSettings  `tfschema:"facebook"`
	GithubAuth                  []GithubAuthSettings    `tfschema:"github"`
	GoogleAuth                  []GoogleAuthSettings    `tfschema:"google"`
	MicrosoftAuth               []MicrosoftAuthSettings `tfschema:"microsoft"`
	TwitterAuth                 []TwitterAuthSettings   `tfschema:"twitter"`
}

var AuthSettingsSchema = shared(func() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 1,
		DiffSuppressFunc: func(k, o, n string, d *pluginsdk.ResourceData) bool {
			if k != "auth_settings.#" {
				return false
			}

			oldVal, _ := d.GetChange("auth_settings")
			if oldVal == nil {
				return false
			}

			oldAuth := oldVal.([]any)
			if len(oldAuth) > 0 {
				if oldAuthMap, ok := oldAuth[0].(map[string]any); ok {
					// Suppress removal of `auth_settings` block if `auth_settings` was disabled (either explicitly or by omitting `auth_settings` block)
					if !oldAuthMap["enabled"].(bool) && o == "1" && n == "0" {
						return true
					}
				}
			}

			return false
		},
		DiffSuppressOnRefresh: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"enabled": {
					Description: "Whether the Authentication / Authorization feature should be enabled.",
					Type:        pluginsdk.TypeBool,
					Required:    true,
				},

				"additional_login_parameters": {
					Description: "A map of Login Parameters to send to the OpenID Connect authorization endpoint when a user logs in.",
					Type:        pluginsdk.TypeMap,
					Optional:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"allowed_external_redirect_urls": {
					Description: "A list of External URLs that can be redirected to as part of logging in or logging out of the Windows Web App.",
					Type:        pluginsdk.TypeList,
					Optional:    true,
					Computed:    true, // azignore:AZS007 - pre-existing violation
					Elem: &pluginsdk.Schema{
						Type:         pluginsdk.TypeString,
						ValidateFunc: validation.StringIsNotEmpty,
					},
				},

				"default_provider": {
					Description: "The default authentication provider to use when multiple providers are configured.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					// Note: O+C because Once set, cannot be unset
					Computed:     true,
					ValidateFunc: validation.StringInSlice(webapps.PossibleValuesForBuiltInAuthenticationProvider(), false),
				},

				"issuer": {
					Description:  "The OpenID Connect Issuer URI that represents the entity which issues access tokens.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.IsURLWithScheme([]string{"http", "https"}),
				},

				"runtime_version": {
					Description: "The RuntimeVersion of the Authentication / Authorization feature in use.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					Computed:    true, // azignore:AZS007 - pre-existing violation
				},

				"token_refresh_extension_hours": {
					Description: "The number of hours after session token expiration that a session token can be used to call the token refresh API.",
					Type:        pluginsdk.TypeFloat,
					Optional:    true,
					Default:     72,
					DiffSuppressFunc: func(k, o, n string, d *pluginsdk.ResourceData) bool {
						// If `auth_settings` is not defined in config, the Create request doesn't send an `auth_settings` request.
						// Azure returns nothing for `tokenRefreshExtensionHours`, and the zero-value is set into state.
						// This then causes a diff on subsequent plans where Terraform wants to change from `0` to the default of `72`. So we'll suppress it.
						authSettingsVal, authSettingsDiags := d.GetRawConfigAt(ctyhelpers.ConstructCtyPath("auth_settings"))
						if !authSettingsDiags.HasError() && authSettingsVal.IsKnown() {
							return authSettingsVal.LengthInt() == 0 && o == "0" && n == "72"
						}

						return false
					},
					DiffSuppressOnRefresh: true,
				},

				"token_store_enabled": {
					Description: "Whether the Windows Web App should durably store platform-specific security tokens that are obtained during login flows.",
					Type:        pluginsdk.TypeBool,
					Optional:    true,
					Default:     false,
				},

				"unauthenticated_client_action": {
					Description: "The action to take when an unauthenticated client attempts to access the app.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					// Note: O+C because Once set, cannot be removed
					Computed:     true,
					ValidateFunc: validation.StringInSlice(webapps.PossibleValuesForUnauthenticatedClientAction(), false),
				},

				"active_directory": AadAuthSettingsSchema(),

				"facebook": FacebookAuthSettingsSchema(),

				"github": GithubAuthSettingsSchema(),

				"google": GoogleAuthSettingsSchema(),

				"microsoft": MicrosoftAuthSettingsSchema(),

				"twitter": TwitterAuthSettingsSchema(),
			},
		},
	}
})

var AuthSettingsSchemaComputed = shared(func() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Computed: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"enabled": {
					Description: "Whether the Authentication / Authorization feature is enabled.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"additional_login_parameters": {
					Description: "The map of Login Parameters sent to the OpenID Connect authorization endpoint when a user logs in.",
					Type:        pluginsdk.TypeMap,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"allowed_external_redirect_urls": {
					Description: "A list of External URLs that can be redirected to as part of logging in or logging out of the Windows Web App.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"default_provider": {
					Description: "The default authentication provider used when multiple providers are configured.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"issuer": {
					Description: "The OpenID Connect Issuer URI that represents the entity which issues access tokens.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"runtime_version": {
					Description: "The RuntimeVersion of the Authentication / Authorization feature in use.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"token_refresh_extension_hours": {
					Description: "The number of hours after session token expiration that a session token can be used to call the token refresh API.",
					Type:        pluginsdk.TypeFloat,
					Computed:    true,
				},

				"token_store_enabled": {
					Description: "Whether platform-specific security tokens that are obtained during login flows are durably stored.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"unauthenticated_client_action": {
					Description: "The action taken when an unauthenticated client attempts to access the app.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"active_directory": AadAuthSettingsSchemaComputed(),

				"facebook": FacebookAuthSettingsSchemaComputed(),

				"github": GithubAuthSettingsSchemaComputed(),

				"google": GoogleAuthSettingsSchemaComputed(),

				"microsoft": MicrosoftAuthSettingsSchemaComputed(),

				"twitter": TwitterAuthSettingsSchemaComputed(),
			},
		},
	}
})

type AadAuthSettings struct {
	ClientId                string   `tfschema:"client_id"`
	ClientSecret            string   `tfschema:"client_secret"`
	ClientSecretSettingName string   `tfschema:"client_secret_setting_name"`
	AllowedAudiences        []string `tfschema:"allowed_audiences"`
}

func AadAuthSettingsSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"client_id": {
					Description:  "The ID of the Client to use to authenticate with Azure Active Directory.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"client_secret": {
					Description:  "The Client Secret for the Client ID.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Sensitive:    true,
					ValidateFunc: validation.StringIsNotEmpty,
					ConflictsWith: []string{
						"auth_settings.0.active_directory.0.client_secret_setting_name",
					},
				},

				"client_secret_setting_name": {
					Description:  "The App Setting name that contains the client secret of the Client.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringIsNotEmpty,
					ConflictsWith: []string{
						"auth_settings.0.active_directory.0.client_secret",
					},
				},

				"allowed_audiences": {
					Description: "A list of Allowed audience values to consider when validating JWTs issued by Azure Active Directory.",
					Type:        pluginsdk.TypeList,
					Optional:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},
			},
		},
	}
}

func AadAuthSettingsSchemaComputed() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Computed: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"client_id": {
					Description: "The ID of the Client to use to authenticate with Azure Active Directory.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"client_secret": {
					Description: "The Client Secret for the Client ID.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"client_secret_setting_name": {
					Description: "The App Setting name that contains the client secret of the Client.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"allowed_audiences": {
					Description: "The list of Allowed audience values considered when validating JWTs issued by Azure Active Directory.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},
			},
		},
	}
}

type FacebookAuthSettings struct {
	AppId                string   `tfschema:"app_id"`
	AppSecret            string   `tfschema:"app_secret"`
	AppSecretSettingName string   `tfschema:"app_secret_setting_name"`
	OauthScopes          []string `tfschema:"oauth_scopes"`
}

func FacebookAuthSettingsSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"app_id": {
					Description:  "The App ID of the Facebook app used for login.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"app_secret": {
					Description:  "The App Secret of the Facebook app used for Facebook Login.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Sensitive:    true,
					ValidateFunc: validation.StringIsNotEmpty,
					ExactlyOneOf: []string{
						"auth_settings.0.facebook.0.app_secret",
						"auth_settings.0.facebook.0.app_secret_setting_name",
					},
				},

				"app_secret_setting_name": {
					Description:  "The app setting name that contains the `app_secret` value used for Facebook Login.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringIsNotEmpty,
					ExactlyOneOf: []string{
						"auth_settings.0.facebook.0.app_secret",
						"auth_settings.0.facebook.0.app_secret_setting_name",
					},
				},

				"oauth_scopes": {
					Description: "A list of OAuth 2.0 scopes to be requested as part of Facebook Login authentication.",
					Type:        pluginsdk.TypeList,
					Optional:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},
			},
		},
	}
}

func FacebookAuthSettingsSchemaComputed() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Computed: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"app_id": {
					Description: "The App ID of the Facebook app used for login.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"app_secret": {
					Description: "The App Secret of the Facebook app used for Facebook Login.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"app_secret_setting_name": {
					Description: "The app setting name that contains the `app_secret` value used for Facebook Login.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"oauth_scopes": {
					Description: "The list of OAuth 2.0 scopes requested as part of Facebook Login authentication.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},
			},
		},
	}
}

type GoogleAuthSettings struct {
	ClientId                string   `tfschema:"client_id"`
	ClientSecret            string   `tfschema:"client_secret"`
	ClientSecretSettingName string   `tfschema:"client_secret_setting_name"`
	OauthScopes             []string `tfschema:"oauth_scopes"`
}

func GoogleAuthSettingsSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"client_id": {
					Description:  "The OpenID Connect Client ID for the Google web application.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"client_secret": {
					Description:  "The client secret associated with the Google web application.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Sensitive:    true,
					ValidateFunc: validation.StringIsNotEmpty,
					ExactlyOneOf: []string{
						"auth_settings.0.google.0.client_secret",
						"auth_settings.0.google.0.client_secret_setting_name",
					},
				},

				"client_secret_setting_name": {
					Description:  "The app setting name that contains the `client_secret` value used for Google Login.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringIsNotEmpty,
					ExactlyOneOf: []string{
						"auth_settings.0.google.0.client_secret",
						"auth_settings.0.google.0.client_secret_setting_name",
					},
				},

				"oauth_scopes": {
					Description: "A list of OAuth 2.0 scopes that will be requested as part of Google Sign-In authentication. If not specified, `openid`, `profile`, and `email` are used as default scopes.",
					Type:        pluginsdk.TypeList,
					Optional:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},
			},
		},
	}
}

func GoogleAuthSettingsSchemaComputed() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Computed: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"client_id": {
					Description: "The OpenID Connect Client ID for the Google web application.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"client_secret": {
					Description: "The client secret associated with the Google web application.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"client_secret_setting_name": {
					Description: "The app setting name that contains the `client_secret` value used for Google Login.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"oauth_scopes": {
					Description: "The list of OAuth 2.0 scopes that requested as part of Google Sign-In authentication.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},
			},
		},
	}
}

type MicrosoftAuthSettings struct {
	ClientId                string   `tfschema:"client_id"`
	ClientSecret            string   `tfschema:"client_secret"`
	ClientSecretSettingName string   `tfschema:"client_secret_setting_name"`
	OauthScopes             []string `tfschema:"oauth_scopes"`
}

func MicrosoftAuthSettingsSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"client_id": {
					Description:  "The OAuth 2.0 client ID that was created for the app used for authentication.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"client_secret": {
					Description:  "The OAuth 2.0 client secret that was created for the app used for authentication.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					Sensitive:    true,
					ValidateFunc: validation.StringIsNotEmpty,
					ExactlyOneOf: []string{
						"auth_settings.0.microsoft.0.client_secret",
						"auth_settings.0.microsoft.0.client_secret_setting_name",
					},
				},

				"client_secret_setting_name": {
					Description:  "The app setting name containing the OAuth 2.0 client secret that was created for the app used for authentication.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringIsNotEmpty,
					ExactlyOneOf: []string{
						"auth_settings.0.microsoft.0.client_secret",
						"auth_settings.0.microsoft.0.client_secret_setting_name",
					},
				},

				"oauth_scopes": {
					Description: "The list of OAuth 2.0 scopes that will be requested as part of Microsoft Account authentication. If not specified, `wl.basic` is used as the default scope.",
					Type:        pluginsdk.TypeList,
					Optional:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},
			},
		},
	}
}

func MicrosoftAuthSettingsSchemaComputed() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Computed: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"client_id": {
					Description: "The OAuth 2.0 client ID that was created for the app used for authentication.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"client_secret": {
					Description: "The OAuth 2.0 client secret that was created for the app used for authentication.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"client_secret_setting_name": {
					Description: "The app setting name containing the OAuth 2.0 client secret that was created for the app used for authentication.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"oauth_scopes": {
					Description: "The list of OAuth 2.0 scopes requested as part of Microsoft Account authentication.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},
			},
		},
	}
}

type TwitterAuthSettings struct {
	ConsumerKey               string `tfschema:"consumer_key"`
	ConsumerSecret            string `tfschema:"consumer_secret"`
	ConsumerSecretSettingName string `tfschema:"consumer_secret_setting_name"`
}

func TwitterAuthSettingsSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"consumer_key": {
					Description: "The OAuth 1.0a consumer key of the Twitter application used for sign-in.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"consumer_secret": {
					Description: "The OAuth 1.0a consumer secret of the Twitter application used for sign-in.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					Sensitive:   true,
					ExactlyOneOf: []string{
						"auth_settings.0.twitter.0.consumer_secret",
						"auth_settings.0.twitter.0.consumer_secret_setting_name",
					},
				},

				"consumer_secret_setting_name": {
					Description: "The app setting name that contains the OAuth 1.0a consumer secret of the Twitter application used for sign-in. Cannot be specified with `consumer_secret`.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
				},
			},
		},
	}
}

func TwitterAuthSettingsSchemaComputed() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Computed: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"consumer_key": {
					Description: "The OAuth 1.0a consumer key of the Twitter application used for sign-in.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"consumer_secret": {
					Description: "The OAuth 1.0a consumer secret of the Twitter application used for sign-in.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"consumer_secret_setting_name": {
					Description: "The app setting name that contains the OAuth 1.0a consumer secret of the Twitter application used for sign-in.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
			},
		},
	}
}

type GithubAuthSettings struct {
	ClientId                string   `tfschema:"client_id"`
	ClientSecret            string   `tfschema:"client_secret"`
	ClientSecretSettingName string   `tfschema:"client_secret_setting_name"`
	OAuthScopes             []string `tfschema:"oauth_scopes"`
}

func GithubAuthSettingsSchema() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"client_id": {
					Description: "The ID of the GitHub app used for login.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"client_secret": {
					Description: "The Client Secret of the GitHub app used for GitHub Login.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					Sensitive:   true,
					ExactlyOneOf: []string{
						"auth_settings.0.github.0.client_secret",
						"auth_settings.0.github.0.client_secret_setting_name",
					},
				},

				"client_secret_setting_name": {
					Description: "The app setting name that contains the `client_secret` value used for GitHub Login.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					ExactlyOneOf: []string{
						"auth_settings.0.github.0.client_secret",
						"auth_settings.0.github.0.client_secret_setting_name",
					},
				},

				"oauth_scopes": {
					Description: "A list of OAuth 2.0 scopes that will be requested as part of GitHub Login authentication.",
					Type:        pluginsdk.TypeList,
					Optional:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},
			},
		},
	}
}

func GithubAuthSettingsSchemaComputed() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Computed: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"client_id": {
					Description: "The ID of the GitHub app used for login.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"client_secret": {
					Description: "The Client Secret of the GitHub app used for GitHub Login.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
					Sensitive:   true,
				},

				"client_secret_setting_name": {
					Description: "The app setting name that contains the `client_secret` value used for GitHub Login.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"oauth_scopes": {
					Description: "The list of OAuth 2.0 scopes requested as part of GitHub Login authentication.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},
			},
		},
	}
}

func ExpandIpRestrictions(restrictions []IpRestriction) (*[]webapps.IPSecurityRestriction, error) {
	expanded := make([]webapps.IPSecurityRestriction, 0)
	if len(restrictions) == 0 {
		return &expanded, nil
	}

	for _, v := range restrictions {
		if err := v.Validate(); err != nil {
			return nil, err
		}

		var restriction webapps.IPSecurityRestriction
		if v.Name != "" {
			restriction.Name = pointer.To(v.Name)
		}

		if v.IpAddress != "" {
			restriction.IPAddress = pointer.To(v.IpAddress)
		}

		if v.ServiceTag != "" {
			restriction.IPAddress = pointer.To(v.ServiceTag)
			restriction.Tag = pointer.To(webapps.IPFilterTagServiceTag)
		}

		if v.VnetSubnetId != "" {
			restriction.VnetSubnetResourceId = pointer.To(v.VnetSubnetId)
		}

		if v.Description != "" {
			restriction.Description = pointer.To(v.Description)
		}

		restriction.Priority = pointer.To(v.Priority)

		restriction.Action = pointer.To(v.Action)

		restriction.Headers = ExpandIpRestrictionHeaders(v.Headers)

		expanded = append(expanded, restriction)
	}

	return &expanded, nil
}

func ExpandIpRestrictionHeaders(headers []IpRestrictionHeaders) *map[string][]string {
	result := make(map[string][]string)
	if len(headers) == 0 {
		return nil
	}

	for _, v := range headers {
		if len(v.XForwardedHost) > 0 {
			result["x-forwarded-host"] = v.XForwardedHost
		}
		if len(v.XForwardedFor) > 0 {
			result["x-forwarded-for"] = v.XForwardedFor
		}
		if len(v.XAzureFDID) > 0 {
			result["x-azure-fdid"] = v.XAzureFDID
		}
		if len(v.XFDHealthProbe) > 0 {
			result["x-fd-healthprobe"] = v.XFDHealthProbe
		}
	}

	return &result
}

func ExpandAuthSettings(auth []AuthSettings) *webapps.SiteAuthSettings {
	result := &webapps.SiteAuthSettings{}
	if len(auth) == 0 {
		return result
	}

	props := &webapps.SiteAuthSettingsProperties{}

	v := auth[0]

	props.Enabled = pointer.To(v.Enabled)

	additionalLoginParams := make([]string, 0)
	if len(v.AdditionalLoginParameters) > 0 {
		for k, s := range v.AdditionalLoginParameters {
			additionalLoginParams = append(additionalLoginParams, fmt.Sprintf("%s=%s", k, s))
		}
	}
	props.AdditionalLoginParams = &additionalLoginParams

	props.AllowedExternalRedirectURLs = &v.AllowedExternalRedirectURLs

	props.DefaultProvider = pointer.ToEnum[webapps.BuiltInAuthenticationProvider](v.DefaultProvider)

	props.Issuer = pointer.To(v.Issuer)

	props.RuntimeVersion = pointer.To(v.RuntimeVersion)

	props.TokenStoreEnabled = pointer.To(v.TokenStoreEnabled)

	props.TokenRefreshExtensionHours = pointer.To(v.TokenRefreshExtensionHours)

	props.UnauthenticatedClientAction = pointer.ToEnum[webapps.UnauthenticatedClientAction](v.UnauthenticatedClientAction)

	a := AadAuthSettings{}
	if len(v.AzureActiveDirectoryAuth) > 0 {
		a = v.AzureActiveDirectoryAuth[0]
	}
	props.ClientId = pointer.To(a.ClientId)

	if a.ClientSecret != "" {
		props.ClientSecret = pointer.To(a.ClientSecret)
	}

	if a.ClientSecretSettingName != "" {
		props.ClientSecretSettingName = pointer.To(a.ClientSecretSettingName)
	}

	props.AllowedAudiences = &a.AllowedAudiences

	f := FacebookAuthSettings{}
	if len(v.FacebookAuth) > 0 {
		f = v.FacebookAuth[0]
	}
	props.FacebookAppId = pointer.To(f.AppId)
	props.FacebookAppSecret = pointer.To(f.AppSecret)
	props.FacebookAppSecretSettingName = pointer.To(f.AppSecretSettingName)
	props.FacebookOAuthScopes = &f.OauthScopes

	gh := GithubAuthSettings{}
	if len(v.GithubAuth) > 0 {
		gh = v.GithubAuth[0]
	}
	props.GitHubClientId = pointer.To(gh.ClientId)
	props.GitHubClientSecret = pointer.To(gh.ClientSecret)
	props.GitHubClientSecretSettingName = pointer.To(gh.ClientSecretSettingName)
	props.GitHubOAuthScopes = &gh.OAuthScopes

	g := GoogleAuthSettings{}
	if len(v.GoogleAuth) > 0 {
		g = v.GoogleAuth[0]
	}

	props.GoogleClientId = pointer.To(g.ClientId)
	props.GoogleClientSecret = pointer.To(g.ClientSecret)
	props.GoogleClientSecretSettingName = pointer.To(g.ClientSecretSettingName)
	props.GoogleOAuthScopes = &g.OauthScopes

	m := MicrosoftAuthSettings{}
	if len(v.MicrosoftAuth) > 0 {
		m = v.MicrosoftAuth[0]
	}
	props.MicrosoftAccountClientId = pointer.To(m.ClientId)
	props.MicrosoftAccountClientSecret = pointer.To(m.ClientSecret)
	props.MicrosoftAccountClientSecretSettingName = pointer.To(m.ClientSecretSettingName)
	props.MicrosoftAccountOAuthScopes = &m.OauthScopes

	t := TwitterAuthSettings{}
	if len(v.TwitterAuth) > 0 {
		t = v.TwitterAuth[0]
	}
	props.TwitterConsumerKey = pointer.To(t.ConsumerKey)
	props.TwitterConsumerSecret = pointer.To(t.ConsumerSecret)
	props.TwitterConsumerSecretSettingName = pointer.To(t.ConsumerSecretSettingName)

	result.Properties = props

	return result
}

func FlattenAuthSettings(auth *webapps.SiteAuthSettings) []AuthSettings {
	if auth == nil || auth.Properties == nil || strings.ToLower(pointer.From(auth.Properties.ConfigVersion)) != "v1" {
		return []AuthSettings{}
	}

	props := *auth.Properties

	result := AuthSettings{
		DefaultProvider:             pointer.FromEnum(props.DefaultProvider),
		UnauthenticatedClientAction: pointer.FromEnum(props.UnauthenticatedClientAction),
	}

	if props.Enabled != nil {
		result.Enabled = *props.Enabled
	}

	if props.AdditionalLoginParams != nil {
		params := make(map[string]string)
		for _, v := range *props.AdditionalLoginParams {
			parts := strings.Split(v, "=")
			if len(parts) != 2 {
				continue
			}
			params[parts[0]] = parts[1]
		}
		result.AdditionalLoginParameters = params
	}

	result.AllowedExternalRedirectURLs = pointer.From(props.AllowedExternalRedirectURLs)

	if props.Issuer != nil {
		result.Issuer = *props.Issuer
	}

	if props.RuntimeVersion != nil {
		result.RuntimeVersion = *props.RuntimeVersion
	}

	if props.TokenRefreshExtensionHours != nil {
		result.TokenRefreshExtensionHours = *props.TokenRefreshExtensionHours
	}

	if props.TokenStoreEnabled != nil {
		result.TokenStoreEnabled = *props.TokenStoreEnabled
	}

	// AAD Auth
	if props.ClientId != nil {
		aadAuthSettings := AadAuthSettings{
			ClientId: *props.ClientId,
		}

		if props.ClientSecret != nil {
			aadAuthSettings.ClientSecret = *props.ClientSecret
		}

		if props.ClientSecretSettingName != nil {
			aadAuthSettings.ClientSecretSettingName = *props.ClientSecretSettingName
		}

		if props.AllowedAudiences != nil {
			aadAuthSettings.AllowedAudiences = *props.AllowedAudiences
		}

		result.AzureActiveDirectoryAuth = []AadAuthSettings{aadAuthSettings}
	}

	if props.FacebookAppId != nil {
		facebookAuthSettings := FacebookAuthSettings{
			AppId: *props.FacebookAppId,
		}

		if props.FacebookAppSecret != nil {
			facebookAuthSettings.AppSecret = *props.FacebookAppSecret
		}

		if props.FacebookAppSecretSettingName != nil {
			facebookAuthSettings.AppSecretSettingName = *props.FacebookAppSecretSettingName
		}

		if props.FacebookOAuthScopes != nil {
			facebookAuthSettings.OauthScopes = *props.FacebookOAuthScopes
		}

		result.FacebookAuth = []FacebookAuthSettings{facebookAuthSettings}
	}

	if props.GitHubClientId != nil {
		githubAuthSetting := GithubAuthSettings{
			ClientId: *props.GitHubClientId,
		}

		if props.GitHubClientSecret != nil {
			githubAuthSetting.ClientSecret = *props.GitHubClientSecret
		}

		if props.GitHubClientSecretSettingName != nil {
			githubAuthSetting.ClientSecretSettingName = *props.GitHubClientSecretSettingName
		}

		result.GithubAuth = []GithubAuthSettings{githubAuthSetting}
	}

	if props.GoogleClientId != nil {
		googleAuthSettings := GoogleAuthSettings{
			ClientId: *props.GoogleClientId,
		}

		if props.GoogleClientSecret != nil {
			googleAuthSettings.ClientSecret = *props.GoogleClientSecret
		}

		if props.GoogleClientSecretSettingName != nil {
			googleAuthSettings.ClientSecretSettingName = *props.GoogleClientSecretSettingName
		}

		if props.GoogleOAuthScopes != nil {
			googleAuthSettings.OauthScopes = *props.GoogleOAuthScopes
		}

		result.GoogleAuth = []GoogleAuthSettings{googleAuthSettings}
	}

	if props.MicrosoftAccountClientId != nil {
		microsoftAuthSettings := MicrosoftAuthSettings{
			ClientId: *props.MicrosoftAccountClientId,
		}

		if props.MicrosoftAccountClientSecret != nil {
			microsoftAuthSettings.ClientSecret = *props.MicrosoftAccountClientSecret
		}

		if props.MicrosoftAccountClientSecretSettingName != nil {
			microsoftAuthSettings.ClientSecretSettingName = *props.MicrosoftAccountClientSecretSettingName
		}

		if props.MicrosoftAccountOAuthScopes != nil {
			microsoftAuthSettings.OauthScopes = *props.MicrosoftAccountOAuthScopes
		}

		result.MicrosoftAuth = []MicrosoftAuthSettings{microsoftAuthSettings}
	}

	if props.TwitterConsumerKey != nil {
		twitterAuthSetting := TwitterAuthSettings{
			ConsumerKey: *props.TwitterConsumerKey,
		}
		if props.TwitterConsumerSecret != nil {
			twitterAuthSetting.ConsumerSecret = *props.TwitterConsumerSecret
		}
		if props.TwitterConsumerSecretSettingName != nil {
			twitterAuthSetting.ConsumerSecretSettingName = *props.TwitterConsumerSecretSettingName
		}

		result.TwitterAuth = []TwitterAuthSettings{twitterAuthSetting}
	}

	return []AuthSettings{result}
}

func FlattenIpRestrictions(ipRestrictionsList *[]webapps.IPSecurityRestriction) []IpRestriction {
	if ipRestrictionsList == nil {
		return []IpRestriction{}
	}

	ipRestrictions := make([]IpRestriction, 0, len(*ipRestrictionsList))
	for _, v := range *ipRestrictionsList {
		ipRestriction := IpRestriction{}

		if v.Name != nil {
			ipRestriction.Name = *v.Name
		}

		if v.IPAddress != nil {
			if *v.IPAddress == "Any" {
				continue
			}

			if v.Tag != nil && *v.Tag == webapps.IPFilterTagServiceTag {
				ipRestriction.ServiceTag = *v.IPAddress
			} else {
				ipRestriction.IpAddress = *v.IPAddress
			}
		}

		if v.VnetSubnetResourceId != nil {
			ipRestriction.VnetSubnetId = *v.VnetSubnetResourceId
		}

		if v.Priority != nil {
			ipRestriction.Priority = *v.Priority
		}

		if v.Action != nil {
			ipRestriction.Action = *v.Action
		}

		ipRestriction.Headers = FlattenIpRestrictionHeaders(pointer.From(v.Headers))
		if v.Description != nil {
			ipRestriction.Description = *v.Description
		}

		ipRestrictions = append(ipRestrictions, ipRestriction)
	}

	return ipRestrictions
}

func FlattenIpRestrictionHeaders(headers map[string][]string) []IpRestrictionHeaders {
	if len(headers) == 0 {
		return []IpRestrictionHeaders{}
	}
	ipRestrictionHeader := IpRestrictionHeaders{}
	if xForwardFor, ok := headers["x-forwarded-for"]; ok {
		ipRestrictionHeader.XForwardedFor = xForwardFor
	}

	if xForwardedHost, ok := headers["x-forwarded-host"]; ok {
		ipRestrictionHeader.XForwardedHost = xForwardedHost
	}

	if xAzureFDID, ok := headers["x-azure-fdid"]; ok {
		ipRestrictionHeader.XAzureFDID = xAzureFDID
	}

	if xFDHealthProbe, ok := headers["x-fd-healthprobe"]; ok {
		ipRestrictionHeader.XFDHealthProbe = xFDHealthProbe
	}

	return []IpRestrictionHeaders{ipRestrictionHeader}
}

func FlattenWebStringDictionary(input *webapps.StringDictionary) map[string]string {
	result := make(map[string]string)
	if input != nil && input.Properties != nil {
		maps.Copy(result, *input.Properties)
	}
	return result
}

func FlattenSiteCredentials(input *webapps.User) []SiteCredential {
	var result []SiteCredential
	if input == nil || input.Properties == nil {
		return []SiteCredential{}
	}

	userProps := *input.Properties
	result = append(result, SiteCredential{
		Username: userProps.PublishingUserName,
		Password: pointer.From(userProps.PublishingPassword),
	})

	return result
}

func FlattenSiteCredentialsLogicApp(input *webapps.User) []SiteCredentialLogicApp {
	var result []SiteCredentialLogicApp
	if input == nil || input.Properties == nil {
		return []SiteCredentialLogicApp{}
	}

	userProps := *input.Properties
	result = append(result, SiteCredentialLogicApp{
		Username: userProps.PublishingUserName,
		Password: pointer.From(userProps.PublishingPassword),
	})

	return result
}

type StickySettings struct {
	AppSettingNames       []string `tfschema:"app_setting_names"`
	ConnectionStringNames []string `tfschema:"connection_string_names"`
}

var StickySettingsSchema = shared(func() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"app_setting_names": {
					Type:     pluginsdk.TypeList,
					Optional: true,
					MinItems: 1,
					AtLeastOneOf: []string{
						"sticky_settings.0.app_setting_names",
						"sticky_settings.0.connection_string_names",
					},
					Elem: &pluginsdk.Schema{
						Type:         pluginsdk.TypeString,
						ValidateFunc: validation.StringIsNotEmpty,
					},
				},

				"connection_string_names": {
					Type:     pluginsdk.TypeList,
					Optional: true,
					MinItems: 1,
					AtLeastOneOf: []string{
						"sticky_settings.0.app_setting_names",
						"sticky_settings.0.connection_string_names",
					},
					Elem: &pluginsdk.Schema{
						Type:         pluginsdk.TypeString,
						ValidateFunc: validation.StringIsNotEmpty,
					},
				},
			},
		},
	}
})

var StickySettingsComputedSchema = shared(func() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Computed: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"app_setting_names": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"connection_string_names": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},
			},
		},
	}
})

func ExpandStickySettings(input []StickySettings) *webapps.SlotConfigNames {
	if len(input) == 0 {
		return nil
	}

	return &webapps.SlotConfigNames{
		AppSettingNames:       &input[0].AppSettingNames,
		ConnectionStringNames: &input[0].ConnectionStringNames,
	}
}

func FlattenStickySettings(input *webapps.SlotConfigNames) []StickySettings {
	result := StickySettings{}
	if input == nil || (len(pointer.From(input.AppSettingNames)) == 0 && len(pointer.From(input.ConnectionStringNames)) == 0) {
		return []StickySettings{}
	}

	if input.AppSettingNames != nil && len(*input.AppSettingNames) > 0 {
		result.AppSettingNames = *input.AppSettingNames
	}

	if input.ConnectionStringNames != nil && len(*input.ConnectionStringNames) > 0 {
		result.ConnectionStringNames = *input.ConnectionStringNames
	}

	return []StickySettings{result}
}

// DefaultAuthSettingsProperties returns a `SiteAuthSettingsProperties` struct populated with "empty" and default values to clear previous configuration.
func DefaultAuthSettingsProperties() *webapps.SiteAuthSettingsProperties {
	return &webapps.SiteAuthSettingsProperties{
		Enabled:                                 pointer.To(false),
		AdditionalLoginParams:                   pointer.To(make([]string, 0)),
		AllowedAudiences:                        pointer.To(make([]string, 0)),
		ClientId:                                pointer.To(""),
		ClientSecret:                            pointer.To(""),
		ClientSecretSettingName:                 pointer.To(""),
		ClientSecretCertificateThumbprint:       pointer.To(""),
		FacebookAppId:                           pointer.To(""),
		FacebookAppSecret:                       pointer.To(""),
		FacebookAppSecretSettingName:            pointer.To(""),
		FacebookOAuthScopes:                     pointer.To(make([]string, 0)),
		GitHubClientId:                          pointer.To(""),
		GitHubOAuthScopes:                       pointer.To(make([]string, 0)),
		GitHubClientSecret:                      pointer.To(""),
		GitHubClientSecretSettingName:           pointer.To(""),
		GoogleClientId:                          pointer.To(""),
		GoogleOAuthScopes:                       pointer.To(make([]string, 0)),
		GoogleClientSecret:                      pointer.To(""),
		GoogleClientSecretSettingName:           pointer.To(""),
		Issuer:                                  pointer.To(""),
		MicrosoftAccountClientId:                pointer.To(""),
		MicrosoftAccountOAuthScopes:             pointer.To(make([]string, 0)),
		MicrosoftAccountClientSecret:            pointer.To(""),
		MicrosoftAccountClientSecretSettingName: pointer.To(""),
		TokenRefreshExtensionHours:              pointer.To(72.0),
		TokenStoreEnabled:                       pointer.To(false),
		TwitterConsumerKey:                      pointer.To(""),
		TwitterConsumerSecret:                   pointer.To(""),
		TwitterConsumerSecretSettingName:        pointer.To(""),
	}
}

// shared builds a schema block the first time it is asked for and hands every resource that same block after, so the block must never be changed
// once it is built.
func shared[T any](build func() T) func() T {
	return sync.OnceValue(build)
}
