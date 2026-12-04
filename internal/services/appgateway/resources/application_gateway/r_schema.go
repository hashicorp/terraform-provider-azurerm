// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package application_gateway

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/keyvault"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/applicationgateways"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/webapplicationfirewallpolicies"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/appgateway/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func applicationGatewaySchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name of the Application Gateway.",
			Type:        pluginsdk.TypeString,
			Required:    true,
			ForceNew:    true,
		},

		"location": commonschema.Location(),

		"zones": commonschema.ZonesMultipleOptionalForceNew(),

		"resource_group_name": commonschema.ResourceGroupName(),

		"identity": commonschema.SystemAssignedUserAssignedIdentityOptional(),

		// lintignore:S016,S023
		"backend_address_pool": {
			Type:     pluginsdk.TypeSet,
			Required: true,
			Set:      applicationGatewayBackendAddressPool,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "The name of the Backend Address Pool.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"fqdns": {
						Description: "A list of FQDNs which should be part of the Backend Address Pool.",
						Type:        pluginsdk.TypeSet,
						Optional:    true,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validation.NoZeroValues,
						},
					},

					"ip_addresses": {
						Description: "A list of IP Addresses which should be part of the Backend Address Pool.",
						Type:        pluginsdk.TypeSet,
						Optional:    true,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validation.IsIPv4Address,
						},
					},

					"id": {
						Description: "The ID of the Backend Address Pool.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		// lintignore:S016,S017,S023
		"backend_http_settings": {
			Type:         pluginsdk.TypeSet,
			Optional:     true,
			MinItems:     1,
			Set:          applicationGatewayBackendSettingsHash,
			AtLeastOneOf: []string{"backend_http_settings", "backend"},
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "The name of the Backend HTTP Settings Collection.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"cookie_based_affinity": {
						Description:  "Whether Cookie-Based Affinity is enabled.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(applicationgateways.PossibleValuesForApplicationGatewayCookieBasedAffinity(), false),
					},

					"port": {
						Description:  "The port which should be used for this Backend HTTP Settings Collection.",
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IsPortNumber,
					},

					"protocol": {
						Description: "The Protocol which should be used.",
						Type:        pluginsdk.TypeString,
						Required:    true,
						ValidateFunc: validation.StringInSlice([]string{
							string(applicationgateways.ApplicationGatewayProtocolHTTP),
							string(applicationgateways.ApplicationGatewayProtocolHTTPS),
						}, false),
					},

					"affinity_cookie_name": {
						Description:  "The name of the affinity cookie.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"certificate_chain_validation_enabled": {
						Description: "Whether to validate the certificate chain and expiry on the backend HTTPS servers.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     true,
					},

					"connection_draining": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"enabled": {
									Description: "If connection draining is enabled.",
									Type:        pluginsdk.TypeBool,
									Required:    true,
								},

								"drain_timeout_sec": {
									Description:  "The number of seconds connection draining is active.",
									Type:         pluginsdk.TypeInt,
									Required:     true,
									ValidateFunc: validation.IntBetween(1, 3600),
								},
							},
						},
					},

					"dedicated_backend_connection_enabled": {
						Description: "Whether to use a dedicated backend connection.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},

					"host_name": {
						Description:  "Host header to be sent to the backend servers. Cannot be set if `pick_host_name_from_backend_address` is set to `true`.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"path": {
						Description:  "The Path which should be used as a prefix for all HTTP requests.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringStartsWithOneOf("/"),
					},

					"pick_host_name_from_backend_address": {
						Description: "Whether host header should be picked from the host name of the backend server.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},

					"probe_name": {
						Description: "The name of an associated HTTP Probe.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"request_timeout": {
						Description:  "The request timeout in seconds, which must be between 1 and 86400 seconds.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      30,
						ValidateFunc: validation.IntBetween(1, 86400),
					},

					"sni_name": {
						Description:  "The Server Name Indication (SNI) hostname to send to the backend servers.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"sni_validation_enabled": {
						Description: "Whether to enable Server Name Indication (SNI) validation on the backend HTTPS servers.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     true,
					},

					"trusted_root_certificate_names": {
						Description: "A list of `trusted_root_certificate` names.",
						Type:        pluginsdk.TypeList,
						Optional:    true,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validation.StringIsNotEmpty,
						},
					},

					"id": {
						Description: "The ID of the Backend HTTP Settings Configuration.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"probe_id": {
						Description: "The ID of the associated Probe.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"backend": {
			Type:         pluginsdk.TypeList,
			Optional:     true,
			AtLeastOneOf: []string{"backend_http_settings", "backend"},
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description:  "The name of the Backend Settings Collection.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validate.ApplicationGatewayName,
					},

					"port": {
						Description:  "The port which should be used for this Backend Settings Collection.",
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IsPortNumber,
					},

					"protocol": {
						Description: "The Protocol which should be used.",
						Type:        pluginsdk.TypeString,
						Required:    true,
						ValidateFunc: validation.StringInSlice([]string{
							string(applicationgateways.ApplicationGatewayProtocolTcp),
							string(applicationgateways.ApplicationGatewayProtocolTls),
						}, false),
					},

					"client_ip_preservation_enabled": {
						Description: "Whether client IP preservation is enabled for this Backend Settings Collection.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},

					"host_name": {
						Description:  "Host header to be sent to the backend servers. Can only be set when `protocol` is `Tls`.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"probe_name": {
						Description:  "The name of an associated Probe.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validate.ApplicationGatewayName,
					},

					"timeout_in_seconds": {
						Description:  "The connection timeout in seconds.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      30,
						ValidateFunc: validation.IntBetween(1, 86400),
					},

					"trusted_root_certificate_names": {
						Description: "A list of `trusted_root_certificate` names.",
						Type:        pluginsdk.TypeList,
						Optional:    true,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validate.ApplicationGatewayName,
						},
					},

					"id": {
						Description: "The ID of the Backend Settings Configuration.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"probe_id": {
						Description: "The ID of the associated Probe.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"frontend_ip_configuration": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MinItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "The name of the Frontend IP Configuration.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"subnet_id": {
						Description: "The ID of the Subnet.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"private_ip_address": {
						Description: "The Private IP Address to use for the Application Gateway.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						// Note: O+C because Azure assigns a private IP from the subnet when not specified
						Computed: true,
					},

					"public_ip_address_id": {
						Description: "The ID of a Public IP Address which the Application Gateway should use. The allocation method for the Public IP Address depends on the `sku` of this Application Gateway. Refer to the [Azure documentation for public IP addresses](https://learn.microsoft.com/azure/virtual-network/public-ip-addresses#application-gateways) for details.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"private_ip_address_allocation": {
						Description:  "The Allocation Method for the Private IP Address.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      string(applicationgateways.IPAllocationMethodDynamic),
						ValidateFunc: validation.StringInSlice(applicationgateways.PossibleValuesForIPAllocationMethod(), false),
					},

					"private_link_configuration_name": {
						Description: "The name of the Private Link configuration to use for this frontend IP configuration.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"private_link_configuration_id": {
						Description: "The ID of the associated Private Link configuration.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"id": {
						Description: "The ID of the Frontend IP Configuration.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"frontend_port": {
			Type:     pluginsdk.TypeSet,
			Required: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "The name of the Frontend Port.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"port": {
						Description:  "The port used for this Frontend Port.",
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IsPortNumber,
					},

					"id": {
						Description: "The ID of the Frontend Port.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"gateway_ip_configuration": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MaxItems: 2,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "The Name of this Gateway IP Configuration.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"subnet_id": {
						Description:  "The ID of the Subnet which the Application Gateway should be connected to.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: commonids.ValidateSubnetID,
					},

					"id": {
						Description: "The ID of the Gateway IP Configuration.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"global": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"request_buffering_enabled": {
						Description: "Whether Application Gateway's Request buffer is enabled.",
						Type:        pluginsdk.TypeBool,
						Required:    true,
					},
					"response_buffering_enabled": {
						Description: "Whether Application Gateway's Response buffer is enabled.",
						Type:        pluginsdk.TypeBool,
						Required:    true,
					},
				},
			},
		},

		// lintignore:S016,S023
		"http_listener": {
			Type:         pluginsdk.TypeSet,
			Optional:     true,
			Set:          applicationGatewayHttpListnerHash,
			AtLeastOneOf: []string{"http_listener", "listener"},
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "The Name of the HTTP Listener.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"frontend_ip_configuration_name": {
						Description: "The Name of the Frontend IP Configuration used for this HTTP Listener.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"frontend_port_name": {
						Description: "The name of the Frontend Port to use for this HTTP Listener.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"protocol": {
						Description: "The Protocol to use for this HTTP Listener.",
						Type:        pluginsdk.TypeString,
						Required:    true,
						ValidateFunc: validation.StringInSlice([]string{
							string(applicationgateways.ApplicationGatewayProtocolHTTP),
							string(applicationgateways.ApplicationGatewayProtocolHTTPS),
						}, false),
					},

					"host_name": {
						Description: "The Hostname which should be used for this HTTP Listener. Setting this value changes Listener Type to 'Multi site'.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"host_names": {
						Description: "A list of Hostnames which should be used for this HTTP Listener. It allows special wildcard characters.",
						Type:        pluginsdk.TypeSet,
						Optional:    true,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validation.StringIsNotEmpty,
						},
					},

					"ssl_certificate_name": {
						Description: "The name of the associated SSL Certificate which should be used for this HTTP Listener.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"require_sni": {
						Description: "Whether Server Name Indication should be required.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
					},

					"frontend_ip_configuration_id": {
						Description: "The ID of the associated Frontend Configuration.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"frontend_port_id": {
						Description: "The ID of the associated Frontend Port.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
					"id": {
						Description: "The ID of the HTTP Listener.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"ssl_certificate_id": {
						Description: "The ID of the associated SSL Certificate.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"ssl_profile_id": {
						Description: "The ID of the associated SSL Profile.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"custom_error_configuration": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"status_code": {
									Description:  "Status code of the Application Gateway custom error.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(applicationgateways.PossibleValuesForApplicationGatewayCustomErrorStatusCode(), false),
								},

								"custom_error_page_url": {
									Description: "Error page URL of the Application Gateway custom error.",
									Type:        pluginsdk.TypeString,
									Required:    true,
								},

								"id": {
									Description: "The ID of the Custom Error Configuration.",
									Type:        pluginsdk.TypeString,
									Computed:    true,
								},
							},
						},
					},

					"firewall_policy_id": {
						Description:  "The ID of the Web Application Firewall Policy which should be used for this HTTP Listener.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: webapplicationfirewallpolicies.ValidateApplicationGatewayWebApplicationFirewallPolicyID,
					},

					"ssl_profile_name": {
						Description: "The name of the associated SSL Profile which should be used for this HTTP Listener.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},
				},
			},
		},

		"listener": {
			Type:         pluginsdk.TypeSet,
			Optional:     true,
			Set:          applicationGatewayListenerHash,
			AtLeastOneOf: []string{"http_listener", "listener"},
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description:  "The Name of the Listener.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validate.ApplicationGatewayName,
					},

					"frontend_ip_configuration_name": {
						Description:  "The Name of the Frontend IP Configuration used for this Listener.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validate.ApplicationGatewayName,
					},

					"frontend_port_name": {
						Description:  "The name of the Frontend Port used for this Listener.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validate.ApplicationGatewayName,
					},

					"protocol": {
						Description: "The Protocol to use for this Listener.",
						Type:        pluginsdk.TypeString,
						Required:    true,
						ValidateFunc: validation.StringInSlice([]string{
							string(applicationgateways.ApplicationGatewayProtocolTcp),
							string(applicationgateways.ApplicationGatewayProtocolTls),
						}, false),
					},

					"host_names": {
						Description: "A list of Hostnames which should be used for this Listener. It allows special wildcard characters.",
						Type:        pluginsdk.TypeSet,
						Optional:    true,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validation.StringIsNotEmpty,
						},
					},

					"ssl_certificate_name": {
						Description:  "The name of the associated SSL Certificate which should be used for this Listener.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validate.ApplicationGatewayName,
					},

					"ssl_profile_name": {
						Description:  "The name of the associated SSL Profile which should be used for this Listener.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validate.ApplicationGatewayName,
					},

					"frontend_ip_configuration_id": {
						Description: "The ID of the associated Frontend Configuration.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"frontend_port_id": {
						Description: "The ID of the associated Frontend Port.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"id": {
						Description: "The ID of the Listener.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"ssl_certificate_id": {
						Description: "The ID of the associated SSL Certificate.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"ssl_profile_id": {
						Description: "The ID of the associated SSL Profile.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"fips_enabled": {
			Description: "Whether FIPS is enabled on the Application Gateway.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
		},

		"private_endpoint_connection": {
			Type:     pluginsdk.TypeSet,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "The name of the Private Endpoint connection.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
					"id": {
						Description: "The ID of the Private Endpoint connection.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"private_link_configuration": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description:  "The name of the Private Link configuration.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},
					"ip_configuration": {
						Type:     pluginsdk.TypeList,
						Required: true,
						MinItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"name": {
									Description:  "The name of the IP configuration.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},

								"subnet_id": {
									Description:  "The ID of the subnet the Private Link configuration should connect to.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: commonids.ValidateSubnetID,
								},

								"private_ip_address": {
									Description: "The Static IP Address which should be used.",
									Type:        pluginsdk.TypeString,
									Optional:    true,
									// Note: O+C because Azure assigns a private IP from the subnet when not specified
									Computed: true,
								},

								"private_ip_address_allocation": {
									Description:  "The allocation method used for the Private IP Address.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(applicationgateways.PossibleValuesForIPAllocationMethod(), false),
								},

								"primary": {
									Description: "Whether this is the Primary IP Configuration.",
									Type:        pluginsdk.TypeBool,
									Required:    true,
								},
							},
						},
					},
					"id": {
						Description: "The ID of the Private Link configuration.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"request_routing_rule": {
			Type:         pluginsdk.TypeSet,
			Optional:     true,
			MinItems:     1,
			AtLeastOneOf: []string{"request_routing_rule", "routing_rule"},
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "The Name of this Request Routing Rule.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"rule_type": {
						Description:  "The Type of Routing that should be used for this Rule.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(applicationgateways.PossibleValuesForApplicationGatewayRequestRoutingRuleType(), false),
					},

					"http_listener_name": {
						Description: "The Name of the HTTP Listener which should be used for this Routing Rule.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"backend_address_pool_name": {
						Description: "The Name of the Backend Address Pool which should be used for this Routing Rule. Cannot be set if `redirect_configuration_name` is set.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"backend_http_settings_name": {
						Description: "The Name of the Backend HTTP Settings Collection which should be used for this Routing Rule. Cannot be set if `redirect_configuration_name` is set.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"url_path_map_name": {
						Description: "The Name of the URL Path Map which should be associated with this Routing Rule.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"redirect_configuration_name": {
						Description:  "The Name of the Redirect Configuration which should be used for this Routing Rule. Cannot be set if either `backend_address_pool_name` or `backend_http_settings_name` is set.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"rewrite_rule_set_name": {
						Description:  "The Name of the Rewrite Rule Set which should be used for this Routing Rule. Only valid for v2 SKUs.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"priority": {
						Description:  "Rule evaluation order can be dictated by specifying an integer value from `1` to `20000` with `1` being the highest priority and `20000` being the lowest priority.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						ValidateFunc: validation.IntBetween(1, 20000),
					},

					"backend_address_pool_id": {
						Description: "The ID of the associated Backend Address Pool.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"backend_http_settings_id": {
						Description: "The ID of the associated Backend HTTP Settings Configuration.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"http_listener_id": {
						Description: "The ID of the associated HTTP Listener.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"id": {
						Description: "The ID of the Request Routing Rule.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"url_path_map_id": {
						Description: "The ID of the associated URL Path Map.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"redirect_configuration_id": {
						Description: "The ID of the associated Redirect Configuration.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"rewrite_rule_set_id": {
						Description: "The ID of the associated Rewrite Rule Set.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"routing_rule": {
			Type:         pluginsdk.TypeSet,
			Optional:     true,
			Set:          applicationGatewayRoutingRuleHash,
			AtLeastOneOf: []string{"request_routing_rule", "routing_rule"},
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description:  "The Name of this Routing Rule.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validate.ApplicationGatewayName,
					},

					"backend_address_pool_name": {
						Description:  "The Name of the Backend Address Pool which should be used for this Routing Rule.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validate.ApplicationGatewayName,
					},

					"backend_name": {
						Description:  "The Name of the Backend Settings which should be used for this Routing Rule.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validate.ApplicationGatewayName,
					},

					"listener_name": {
						Description:  "The Name of the Listener which should be used for this Routing Rule.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validate.ApplicationGatewayName,
					},

					"priority": {
						Description:  "The routing rule priority, indicating the order in which rules are evaluated.",
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IntBetween(1, 20000),
					},

					"backend_address_pool_id": {
						Description: "The ID of the associated Backend Address Pool.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"backend_id": {
						Description: "The ID of the associated Backend Settings.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"id": {
						Description: "The ID of the Routing Rule.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"listener_id": {
						Description: "The ID of the associated Listener.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"redirect_configuration": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description:  "Unique name of the redirect configuration block.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"redirect_type": {
						Description:  "The type of redirect.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(applicationgateways.PossibleValuesForApplicationGatewayRedirectType(), false),
					},

					"target_listener_name": {
						Description:  "The name of the listener to redirect to. Cannot be set if `target_url` is set.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"target_url": {
						Description:  "The URL to redirect the request to. Cannot be set if `target_listener_name` is set.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"include_path": {
						Description: "Whether to include the path in the redirected URL.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},

					"include_query_string": {
						Description: "Whether to include the query string in the redirected URL.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},

					"id": {
						Description: "The ID of the Redirect Configuration.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"target_listener_id": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
				},
			},
		},
		"autoscale_configuration": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"min_capacity": {
						Description:  "Minimum capacity for autoscaling.",
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IntBetween(0, 100),
					},
					"max_capacity": {
						Description:  "Maximum capacity for autoscaling.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						ValidateFunc: validation.IntBetween(2, 125),
					},
				},
			},
		},
		"sku": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description:  "The Name of the SKU to use for this Application Gateway.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(applicationgateways.PossibleValuesForApplicationGatewaySkuName(), false),
					},

					"tier": {
						Description:  "The Tier of the SKU to use for this Application Gateway.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(applicationgateways.PossibleValuesForApplicationGatewayTier(), false),
					},

					"capacity": {
						Description: "The Capacity of the SKU to use for this Application Gateway. When using a V1 SKU this value must be between `1` and `32`, and `1` to `125` for a V2 SKU. When using a `Basic` SKU this property must be between `1` and `2`. This property is optional if `autoscale_configuration` is set.",
						Type:        pluginsdk.TypeInt,
						Optional:    true,
					},
				},
			},
		},

		"trusted_root_certificate": {
			Type:     pluginsdk.TypeList, // todo this should probably be a map
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description:  "The Name of the Trusted Root Certificate to use.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"data": {
						Description:  "The contents of the Trusted Root Certificate which should be used.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Sensitive:    true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"key_vault_secret_id": {
						Description:  "The Secret ID of the (base-64 encoded unencrypted PFX) `Secret` or `Certificate` object stored in Azure KeyVault. You need to enable soft delete for the Key Vault to use this feature.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: keyvault.ValidateNestedItemID(keyvault.VersionTypeAny, keyvault.NestedItemTypeSecret),
					},

					"id": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
				},
			},
		},

		// lintignore:XS003
		"ssl_policy": sslProfileSchema(true),

		"http2_enabled": {
			Description: "Whether HTTP2 is enabled on the Application Gateway resource.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
			Default:     false,
		},

		"force_firewall_policy_association": {
			Description: "Whether the Firewall Policy is associated with the Application Gateway.",
			Type:        pluginsdk.TypeBool,
			Optional:    true,
		},

		// lintignore:S016,S023
		"probe": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			Set:      applicationGatewayProbeHash,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"interval": {
						Description:  "The interval between two consecutive probes in seconds.",
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IntBetween(1, 86400),
					},

					"name": {
						Description:  "The name of the Probe.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validate.ApplicationGatewayName,
					},

					"protocol": {
						Description:  "The protocol used for this Probe.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(applicationgateways.PossibleValuesForApplicationGatewayProtocol(), false),
					},

					"timeout": {
						Description:  "The timeout in seconds used for this Probe, which indicates when a Probe becomes unhealthy.",
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IntBetween(1, 86400),
					},

					"unhealthy_threshold": {
						Description:  "The unhealthy threshold for this Probe, which indicates the amount of retries which should be attempted before a node is deemed unhealthy.",
						Type:         pluginsdk.TypeInt,
						Required:     true,
						ValidateFunc: validation.IntBetween(1, 20),
					},

					"host": {
						Description:  "The hostname used for this Probe. If the Application Gateway is configured for a single site, by default the hostname should be specified as `127.0.0.1`, unless otherwise configured in a custom Probe.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					// lintignore:XS003
					"match": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						MaxItems: 1,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"body": {
									Description: "A snippet from the Response Body which must be present in the Response.",
									Type:        pluginsdk.TypeString,
									Optional:    true,
								},

								"status_code": {
									Description: "A list of allowed status codes for this Health Probe.",
									Type:        pluginsdk.TypeList,
									Required:    true,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},
							},
						},
					},

					"minimum_servers": {
						Description: "The minimum number of servers that are always marked as healthy.",
						Type:        pluginsdk.TypeInt,
						Optional:    true,
						Default:     0,
					},

					"path": {
						Description:  "The relative URL path of the Probe.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringStartsWithOneOf("/"),
					},

					"pick_host_name_from_backend_http_settings": {
						Description: "Whether the host header should be picked from the backend HTTP settings.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},

					"port": {
						Description:  "Custom port which will be used for probing the backend servers.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						ValidateFunc: validation.IsPortNumber,
					},

					"proxy_protocol_header_enabled": {
						Description: "Whether the proxy protocol header is enabled for this Probe.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},

					"id": {
						Description: "The ID of the Probe.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"rewrite_rule_set": {
			Description: "Only valid for v2 WAF and Standard SKUs.",
			Type:        pluginsdk.TypeList,
			Optional:    true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description:  "Unique name of the rewrite rule set block.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"rewrite_rule": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"name": {
									Description:  "Unique name of the rewrite rule block.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},

								"rule_sequence": {
									Description:  "Rule sequence of the rewrite rule that determines the order of execution in a set.",
									Type:         pluginsdk.TypeInt,
									Required:     true,
									ValidateFunc: validation.IntBetween(1, 1000),
								},

								"condition": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"variable": {
												Description: "The [variable](https://learn.microsoft.com/azure/application-gateway/rewrite-http-headers#server-variables) of the condition.",
												Type:        pluginsdk.TypeString,
												Required:    true,
											},
											"pattern": {
												Description: "The pattern, either fixed string or regular expression, that evaluates the truthfulness of the condition.",
												Type:        pluginsdk.TypeString,
												Required:    true,
											},
											"ignore_case": {
												Description: "Perform a case in-sensitive comparison.",
												Type:        pluginsdk.TypeBool,
												Optional:    true,
												Default:     false,
											},
											"negate": {
												Description: "Negate the result of the condition evaluation.",
												Type:        pluginsdk.TypeBool,
												Optional:    true,
												Default:     false,
											},
										},
									},
								},

								"request_header_configuration": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"header_name": {
												Description: "Header name of the header configuration.",
												Type:        pluginsdk.TypeString,
												Required:    true,
											},
											"header_value": {
												Description: "Header value of the header configuration. To delete a request header set this property to an empty string.",
												Type:        pluginsdk.TypeString,
												Required:    true,
											},
										},
									},
								},

								"response_header_configuration": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"header_name": {
												Description: "Header name of the header configuration.",
												Type:        pluginsdk.TypeString,
												Required:    true,
											},
											"header_value": {
												Description: "Header value of the header configuration. To delete a response header set this property to an empty string.",
												Type:        pluginsdk.TypeString,
												Required:    true,
											},
											"header_value_matcher": {
												Description: "Rewrites only the header values that match the given pattern. Currently only supported by Azure for the `Set-Cookie` response header.",
												Type:        pluginsdk.TypeList,
												Optional:    true,
												MaxItems:    1,
												Elem: &pluginsdk.Resource{
													Schema: map[string]*pluginsdk.Schema{
														"pattern": {
															Description:  "The regular expression that evaluates the truthfulness of the header value match.",
															Type:         pluginsdk.TypeString,
															Required:     true,
															ValidateFunc: validation.StringIsNotEmpty,
														},
														"ignore_case": {
															Description: "Perform a case in-sensitive comparison.",
															Type:        pluginsdk.TypeBool,
															Optional:    true,
															Default:     false,
														},
														"negate": {
															Description: "Negate the result of the pattern evaluation. The `{capt_header_value_matcher_N}` capture variables cannot be referenced in `header_value` when this is set to `true`.",
															Type:        pluginsdk.TypeBool,
															Optional:    true,
															Default:     false,
														},
													},
												},
											},
										},
									},
								},

								"url": {
									Type:     pluginsdk.TypeList,
									Optional: true,
									MaxItems: 1,
									Elem: &pluginsdk.Resource{
										Schema: map[string]*pluginsdk.Schema{
											"path": {
												Description: "The URL path to rewrite.",
												Type:        pluginsdk.TypeString,
												Optional:    true,
											},
											"query_string": {
												Description: "The query string to rewrite.",
												Type:        pluginsdk.TypeString,
												Optional:    true,
											},

											"components": {
												Description: "The components used to rewrite the URL.",
												Type:        pluginsdk.TypeString,
												Optional:    true,
												ValidateFunc: validation.StringInSlice([]string{
													"path_only",
													"query_string_only",
												}, false),
											},

											"reroute": {
												Description: "Whether the URL path map should be reevaluated after this rewrite has been applied. [More info on rewrite configuration](https://learn.microsoft.com/azure/application-gateway/rewrite-http-headers-url#rewrite-configuration).",
												Type:        pluginsdk.TypeBool,
												Optional:    true,
												Default:     false,
											},
										},
									},
								},
							},
						},
					},

					"id": {
						Description: "The ID of the Rewrite Rule Set.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		// lintignore:S016,S023
		"ssl_certificate": {
			Type:     pluginsdk.TypeSet,
			Optional: true,
			Set:      applicationGatewaySSLCertificate,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "The Name of the SSL certificate that is unique within this Application Gateway.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"data": {
						Description:  "The base64-encoded PFX certificate data.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Sensitive:    true,
						ValidateFunc: validation.StringIsBase64,
						StateFunc:    base64EncodedStateFunc,
					},

					"password": {
						Description: "Password for the PFX file specified in data.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						Sensitive:   true,
					},

					"key_vault_secret_id": {
						Description:  "The Secret ID of the (base-64 encoded unencrypted PFX) `Secret` or `Certificate` object stored in Azure KeyVault. You need to enable soft delete for Key Vault to use this feature.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: keyvault.ValidateNestedItemID(keyvault.VersionTypeAny, keyvault.NestedItemTypeSecret),
					},

					"id": {
						Description: "The ID of the SSL Certificate.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"public_cert_data": {
						Description: "The Public Certificate Data associated with the SSL Certificate.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"trusted_client_certificate": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "The name of the Trusted Client Certificate that is unique within this Application Gateway.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"data": {
						Description: "The base-64 encoded certificate.",
						Type:        pluginsdk.TypeString,
						Required:    true,
						Sensitive:   true,
						StateFunc:   base64EncodedStateFunc,
					},

					"id": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
				},
			},
		},

		"ssl_profile": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "The name of the SSL Profile that is unique within this Application Gateway.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"client_authentication_mode": {
						Description: "The client authentication mode.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						Default:     string(applicationgateways.ApplicationGatewayClientAuthVerificationModesStrict),
						ValidateFunc: validation.StringInSlice(
							applicationgateways.PossibleValuesForApplicationGatewayClientAuthVerificationModes(),
							false,
						),
					},

					"trusted_client_certificate_names": {
						Description: "The names of the Trusted Client Certificates that will be used to authenticate requests from clients.",
						Type:        pluginsdk.TypeList,
						Optional:    true,
						Elem: &pluginsdk.Schema{
							Type:         pluginsdk.TypeString,
							ValidateFunc: validation.StringIsNotEmpty,
						},
					},

					"verify_client_certificate_issuer_dn": {
						Description: "Whether client certificate issuer DN should be verified.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     false,
					},

					"verify_client_certificate_revocation": {
						Description: "The method to check client certificate revocation status.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
						ValidateFunc: validation.StringInSlice([]string{
							string(applicationgateways.ApplicationGatewayClientRevocationOptionsOCSP),
						}, false),
					},

					// lintignore:XS003
					"ssl_policy": sslProfileSchema(false),

					"id": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
				},
			},
		},

		"url_path_map": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Description: "The Name of the URL Path Map.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"default_backend_address_pool_name": {
						Description: "The Name of the Default Backend Address Pool which should be used for this URL Path Map. Cannot be set if `default_redirect_configuration_name` is set.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"default_backend_http_settings_name": {
						Description: "The Name of the Default Backend HTTP Settings Collection which should be used for this URL Path Map. Cannot be set if `default_redirect_configuration_name` is set.",
						Type:        pluginsdk.TypeString,
						Optional:    true,
					},

					"default_redirect_configuration_name": {
						Description:  "The Name of the Default Redirect Configuration which should be used for this URL Path Map. Cannot be set if either `default_backend_address_pool_name` or `default_backend_http_settings_name` is set.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"default_rewrite_rule_set_name": {
						Description:  "The Name of the Default Rewrite Rule Set which should be used for this URL Path Map. Only valid for v2 SKUs.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						ValidateFunc: validation.StringIsNotEmpty,
					},

					"path_rule": {
						Type:     pluginsdk.TypeList,
						Required: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"name": {
									Description: "The Name of the Path Rule.",
									Type:        pluginsdk.TypeString,
									Required:    true,
								},

								"paths": {
									Description: "A list of Paths used in this Path Rule.",
									Type:        pluginsdk.TypeList,
									Required:    true,
									Elem: &pluginsdk.Schema{
										Type: pluginsdk.TypeString,
									},
								},

								"backend_address_pool_name": {
									Description: "The Name of the Backend Address Pool to use for this Path Rule. Cannot be set if `redirect_configuration_name` is set.",
									Type:        pluginsdk.TypeString,
									Optional:    true,
								},

								"backend_http_settings_name": {
									Description: "The Name of the Backend HTTP Settings Collection to use for this Path Rule. Cannot be set if `redirect_configuration_name` is set.",
									Type:        pluginsdk.TypeString,
									Optional:    true,
								},

								"redirect_configuration_name": {
									Description:  "The Name of a Redirect Configuration to use for this Path Rule. Cannot be set if `backend_address_pool_name` or `backend_http_settings_name` is set.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},

								"rewrite_rule_set_name": {
									Description:  "The Name of the Rewrite Rule Set which should be used for this URL Path Map. Only valid for v2 SKUs.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},

								"backend_address_pool_id": {
									Description: "The ID of the Backend Address Pool used in this Path Rule.",
									Type:        pluginsdk.TypeString,
									Computed:    true,
								},

								"backend_http_settings_id": {
									Description: "The ID of the Backend HTTP Settings Collection used in this Path Rule.",
									Type:        pluginsdk.TypeString,
									Computed:    true,
								},

								"redirect_configuration_id": {
									Description: "The ID of the Redirect Configuration used in this Path Rule.",
									Type:        pluginsdk.TypeString,
									Computed:    true,
								},

								"rewrite_rule_set_id": {
									Description: "The ID of the Rewrite Rule Set used in this Path Rule.",
									Type:        pluginsdk.TypeString,
									Computed:    true,
								},

								"id": {
									Description: "The ID of the Path Rule.",
									Type:        pluginsdk.TypeString,
									Computed:    true,
								},

								"firewall_policy_id": {
									Description:  "The ID of the Web Application Firewall Policy which should be used as an HTTP Listener.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ValidateFunc: webapplicationfirewallpolicies.ValidateApplicationGatewayWebApplicationFirewallPolicyID,
								},
							},
						},
					},

					"default_backend_address_pool_id": {
						Description: "The ID of the Default Backend Address Pool.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"default_backend_http_settings_id": {
						Description: "The ID of the Default Backend HTTP Settings Collection.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"default_redirect_configuration_id": {
						Description: "The ID of the Default Redirect Configuration.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"default_rewrite_rule_set_id": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},

					"id": {
						Description: "The ID of the URL Path Map.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"waf_configuration": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"enabled": {
						Description: "Whether the Web Application Firewall is enabled.",
						Type:        pluginsdk.TypeBool,
						Required:    true,
					},

					"firewall_mode": {
						Description:  "The Web Application Firewall Mode.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(applicationgateways.PossibleValuesForApplicationGatewayFirewallMode(), false),
					},

					"rule_set_type": {
						Description:  "The Type of the Rule Set used for this Web Application Firewall.",
						Type:         pluginsdk.TypeString,
						Optional:     true,
						Default:      "OWASP",
						ValidateFunc: validate.ValidateWebApplicationFirewallPolicyRuleSetType,
					},

					"rule_set_version": {
						Description:  "The Version of the Rule Set used for this Web Application Firewall.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validate.ValidateWebApplicationFirewallPolicyRuleSetVersion,
					},
					"file_upload_limit_mb": {
						Description:  "The File Upload Limit in MB.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      100,
						ValidateFunc: validation.IntBetween(1, 750),
					},
					"request_body_check": {
						Description: "Whether Request Body Inspection is enabled.",
						Type:        pluginsdk.TypeBool,
						Optional:    true,
						Default:     true,
					},
					"max_request_body_size_kb": {
						Description:  "The Maximum Request Body Size in KB.",
						Type:         pluginsdk.TypeInt,
						Optional:     true,
						Default:      128,
						ValidateFunc: validation.IntBetween(1, 128),
					},
					"disabled_rule_group": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"rule_group_name": {
									Description:  "The rule group where specific rules should be disabled.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validate.ValidateWebApplicationFirewallPolicyRuleGroupName,
								},

								"rules": {
									Description: "A list of rules which should be disabled in that group. Disables all rules in the specified group if `rules` is not specified.",
									Type:        pluginsdk.TypeList,
									Optional:    true,
									Elem: &pluginsdk.Schema{
										Type:         pluginsdk.TypeInt,
										ValidateFunc: validation.IntAtLeast(1),
									},
								},
							},
						},
					},
					"exclusion": {
						Type:     pluginsdk.TypeList,
						Optional: true,
						Elem: &pluginsdk.Resource{
							Schema: map[string]*pluginsdk.Schema{
								"match_variable": {
									Description:  "Match variable of the exclusion rule to exclude header, cookie or GET arguments.",
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringInSlice(webapplicationfirewallpolicies.PossibleValuesForOwaspCrsExclusionEntryMatchVariable(), false),
								},

								"selector_match_operator": {
									Description:  "Operator which will be used to search in the variable content. If empty will exclude all traffic on this `match_variable`.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ValidateFunc: validation.StringInSlice(webapplicationfirewallpolicies.PossibleValuesForOwaspCrsExclusionEntrySelectorMatchOperator(), false),
								},
								"selector": {
									Description:  "String value which will be used for the filter operation. If empty will exclude all traffic on this `match_variable`.",
									Type:         pluginsdk.TypeString,
									Optional:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},
							},
						},
					},
				},
			},
		},

		"firewall_policy_id": {
			Description:  "The ID of the Web Application Firewall Policy.",
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: webapplicationfirewallpolicies.ValidateApplicationGatewayWebApplicationFirewallPolicyID,
		},

		"custom_error_configuration": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"status_code": {
						Description:  "Status code of the Application Gateway custom error.",
						Type:         pluginsdk.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(applicationgateways.PossibleValuesForApplicationGatewayCustomErrorStatusCode(), false),
					},

					"custom_error_page_url": {
						Description: "Error page URL of the Application Gateway custom error.",
						Type:        pluginsdk.TypeString,
						Required:    true,
					},

					"id": {
						Description: "The ID of the Custom Error Configuration.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},
				},
			},
		},

		"tags": commonschema.Tags(),
	}
}

func sslProfileSchema(computed bool) *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		Computed: computed,
		MaxItems: 1,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"disabled_protocols": {
					Description: "A list of SSL Protocols which should be disabled on this Application Gateway.",
					Type:        pluginsdk.TypeList,
					Optional:    true,
					Elem: &pluginsdk.Schema{
						Type:         pluginsdk.TypeString,
						ValidateFunc: validation.StringInSlice(applicationgateways.PossibleValuesForApplicationGatewaySslProtocol(), false),
					},
				},

				"policy_type": {
					Description:  "The Type of the Policy.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringInSlice(applicationgateways.PossibleValuesForApplicationGatewaySslPolicyType(), false),
				},

				"policy_name": {
					Description: "The Name of the Policy e.g. AppGwSslPolicy20170401S. Not compatible with `disabled_protocols`.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
				},

				"cipher_suites": {
					Description: "A list of accepted cipher suites.",
					Type:        pluginsdk.TypeList,
					Optional:    true,
					Elem: &pluginsdk.Schema{
						Type:         pluginsdk.TypeString,
						ValidateFunc: validation.StringInSlice(applicationgateways.PossibleValuesForApplicationGatewaySslCipherSuite(), false),
					},
				},

				"min_protocol_version": {
					Description:  "The minimal TLS version.",
					Type:         pluginsdk.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringInSlice(applicationgateways.PossibleValuesForApplicationGatewaySslProtocol(), false),
				},
			},
		},
	}
}
