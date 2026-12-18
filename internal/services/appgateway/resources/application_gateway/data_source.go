// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package application_gateway

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/zones"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/applicationgateways"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/webapplicationfirewallpolicies"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	appgatewayclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/appgateway/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Application Gateway.",
		Read:        dataSourceApplicationGatewayRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of this Application Gateway.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"backend_address_pool": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The name of the Backend Address Pool.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"fqdns": {
								Description: "A list of FQDNs which are part of the Backend Address Pool.",
								Type:        pluginsdk.TypeList,
								Computed:    true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
								},
							},
							"ip_addresses": {
								Description: "A list of IP Addresses which are part of the Backend Address Pool.",
								Type:        pluginsdk.TypeList,
								Computed:    true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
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

				"backend_http_settings": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"affinity_cookie_name": {
								Description: "The name of the affinity cookie.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"certificate_chain_validation_enabled": {
								Description: "Whether certificate chain and expiry validation on the backend HTTPS servers is enabled.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},

							"connection_draining": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"enabled": {
											Description: "If connection draining is enabled.",
											Type:        pluginsdk.TypeBool,
											Computed:    true,
										},

										"drain_timeout_sec": {
											Description: "The number of seconds connection draining is active.",
											Type:        pluginsdk.TypeInt,
											Computed:    true,
										},
									},
								},
							},

							"cookie_based_affinity": {
								Description: "Whether Cookie-Based Affinity is enabled.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"dedicated_backend_connection_enabled": {
								Description: "Whether a dedicated backend connection is used.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},

							"host_name": {
								Description: "The host header sent to the backend servers.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"id": {
								Description: "The ID of the Backend HTTP Settings Configuration.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"name": {
								Description: "The name of the Backend HTTP Settings Collection.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"path": {
								Description: "The path used as a prefix for all HTTP requests.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"pick_host_name_from_backend_address": {
								Description: "Whether the host header is picked from the host name of the backend server.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},

							"port": {
								Description: "The port used for this Backend HTTP Settings Collection.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},

							"probe_id": {
								Description: "The ID of the associated Probe.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"probe_name": {
								Description: "The name of the associated Probe.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"protocol": {
								Description: "The protocol used.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"request_timeout": {
								Description: "The request timeout in seconds.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},

							"sni_name": {
								Description: "The Server Name Indication (SNI) hostname sent to the backend servers.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"sni_validation_enabled": {
								Description: "Whether Server Name Indication (SNI) validation on the backend HTTPS servers is enabled.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},

							"trusted_root_certificate_names": {
								Description: "A list of `trusted_root_certificate` names.",
								Type:        pluginsdk.TypeList,
								Computed:    true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
								},
							},
						},
					},
				},

				"backend": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"client_ip_preservation_enabled": {
								Description: "Whether client IP preservation is enabled for the Backend Settings.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},

							"host_name": {
								Description: "The Host Header to use for the Backend Settings.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"id": {
								Description: "The ID of the Backend Settings.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"name": {
								Description: "The Name of the Backend Settings.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"port": {
								Description: "The port which is used for the Backend Settings.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},

							"probe_id": {
								Description: "The ID of the associated Probe.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"probe_name": {
								Description: "The Name of the Probe which is used for the Backend Settings.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"protocol": {
								Description: "The Protocol which is used for the Backend Settings.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"timeout_in_seconds": {
								Description: "The request timeout in seconds for the Backend Settings.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},

							"trusted_root_certificate_names": {
								Description: "A list of `trusted_root_certificate` names.",
								Type:        pluginsdk.TypeList,
								Computed:    true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
								},
							},
						},
					},
				},

				"frontend_ip_configuration": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The name of the Frontend IP Configuration.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"subnet_id": {
								Description: "The ID of the Subnet.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"private_ip_address": {
								Description: "The Private IP Address to use for the Application Gateway.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"public_ip_address_id": {
								Description: "The ID of the Public IP Address which the Application Gateway will use.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"private_ip_address_allocation": {
								Description: "The Allocation Method for the Private IP Address.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"private_link_configuration_name": {
								Description: "The name of the Private Link configuration in use by this Frontend IP Configuration.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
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
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The name of the Frontend Port.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"port": {
								Description: "The port used for this Frontend Port.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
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
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The Name of this Gateway IP Configuration.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"subnet_id": {
								Description: "The ID of the Subnet which the Application Gateway is connected to.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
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
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"request_buffering_enabled": {
								Description: "Whether Application Gateway's Request buffer is enabled.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},
							"response_buffering_enabled": {
								Description: "Whether Application Gateway's Response buffer is enabled.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},
						},
					},
				},

				"http_listener": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The Name of the HTTP Listener.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"frontend_ip_configuration_name": {
								Description: "The Name of the Frontend IP Configuration used for this HTTP Listener.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"frontend_port_name": {
								Description: "The Name of the Frontend Port used for this HTTP Listener.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"protocol": {
								Description: "The Protocol to use for this HTTP Listener.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"host_name": {
								Description: "The Hostname which is used for this HTTP Listener.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"host_names": {
								Description: "A list of Hostname(s) used for this HTTP Listener. It allows special wildcard characters.",
								Type:        pluginsdk.TypeList,
								Computed:    true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
								},
							},

							"ssl_certificate_name": {
								Description: "The name of the associated SSL Certificate which is used for this HTTP Listener.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"require_sni": {
								Description: "Whether Server Name Indication is required.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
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
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"status_code": {
											Description: "Status code of the Application Gateway custom error.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},

										"custom_error_page_url": {
											Description: "Error page URL of the Application Gateway custom error.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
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
								Description: "The ID of the Web Application Firewall Policy which is used for this HTTP Listener.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"ssl_profile_name": {
								Description: "The name of the associated SSL Profile which is used for this HTTP Listener.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"listener": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"frontend_ip_configuration_id": {
								Description: "The ID of the associated Frontend Configuration.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"frontend_ip_configuration_name": {
								Description: "The Name of the Frontend IP Configuration used for this Listener.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"frontend_port_id": {
								Description: "The ID of the associated Frontend Port.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"frontend_port_name": {
								Description: "The Name of the Frontend Port used for this Listener.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"host_names": {
								Description: "A list of Hostname(s) used for this Listener.",
								Type:        pluginsdk.TypeList,
								Computed:    true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
								},
							},

							"id": {
								Description: "The ID of the Listener.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"name": {
								Description: "The Name of the Listener.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"protocol": {
								Description: "The Protocol to use for this Listener.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"ssl_certificate_id": {
								Description: "The ID of the associated SSL Certificate.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"ssl_certificate_name": {
								Description: "The name of the associated SSL Certificate which is used for this Listener.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"ssl_profile_id": {
								Description: "The ID of the associated SSL Profile.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"ssl_profile_name": {
								Description: "The name of the associated SSL Profile which is used for this Listener.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"fips_enabled": {
					Description: "Whether FIPS is enabled on the Application Gateway.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"private_endpoint_connection": {
					Type:     pluginsdk.TypeList,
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
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The name of the Private Link configuration.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"ip_configuration": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"name": {
											Description: "The name of the IP configuration.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},

										"subnet_id": {
											Description: "The ID of the subnet the Private Link configuration is connected to.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},

										"private_ip_address": {
											Description: "The Static IP Address which is used.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},

										"private_ip_address_allocation": {
											Description: "The allocation method used for the Private IP Address.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},

										"primary": {
											Description: "Whether this is the Primary IP Configuration.",
											Type:        pluginsdk.TypeBool,
											Computed:    true,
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
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The Name of this Request Routing Rule.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"rule_type": {
								Description: "The Type of Routing that is used for this Rule.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"http_listener_name": {
								Description: "The Name of the HTTP Listener which is used for this Routing Rule.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"backend_address_pool_name": {
								Description: "The Name of the Backend Address Pool which is used for this Routing Rule.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"backend_http_settings_name": {
								Description: "The Name of the Backend HTTP Settings Collection which is used for this Routing Rule.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"url_path_map_name": {
								Description: "The Name of the URL Path Map which is associated with this Routing Rule.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"redirect_configuration_name": {
								Description: "The Name of the Redirect Configuration which is used for this Routing Rule.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"rewrite_rule_set_name": {
								Description: "The Name of the Rewrite Rule Set which is used for this Routing Rule.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"priority": {
								Description: "The Priority of this Routing Rule.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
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
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"backend_address_pool_id": {
								Description: "The ID of the associated Backend Address Pool.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"backend_address_pool_name": {
								Description: "The Name of the Backend Address Pool which is used for this Routing Rule.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"backend_id": {
								Description: "The ID of the associated Backend Settings.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"backend_name": {
								Description: "The Name of the Backend Settings which is used for this Routing Rule.",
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

							"listener_name": {
								Description: "The Name of the Listener which is used for this Routing Rule.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"name": {
								Description: "The Name of this Routing Rule.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"priority": {
								Description: "The Priority of this Routing Rule.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},
						},
					},
				},

				"redirect_configuration": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "Unique name of the redirect configuration block.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"redirect_type": {
								Description: "The type of redirect.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"target_listener_name": {
								Description: "The name of the listener to redirect to.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"target_url": {
								Description: "The URL to redirect the request to.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"include_path": {
								Description: "Whether the path is included in the redirected URL.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},

							"include_query_string": {
								Description: "Whether the query string is included in the redirected URL.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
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
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"min_capacity": {
								Description: "Minimum capacity for autoscaling.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},

							"max_capacity": {
								Description: "Maximum capacity for autoscaling.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},
						},
					},
				},
				"sku": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The Name of the SKU in use for this Application Gateway.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"tier": {
								Description: "The Tier of the SKU in use for this Application Gateway.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"capacity": {
								Description: "The Capacity of the SKU in use for this Application Gateway.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},
						},
					},
				},

				"trusted_root_certificate": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The Name of the Trusted Root Certificate in use.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"key_vault_secret_id": {
								Description: "The Secret ID of (base-64 encoded unencrypted PFX) `Secret` or `Certificate` object stored in Azure KeyVault.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"id": {
								Description: "The ID of the Trusted Root Certificate in use.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"ssl_policy": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"disabled_protocols": {
								Description: "A list of SSL Protocols which are disabled on this Application Gateway.",
								Type:        pluginsdk.TypeList,
								Computed:    true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
								},
							},

							"policy_type": {
								Description: "The Type of the Policy.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"policy_name": {
								Description: "The Name of the Policy.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"cipher_suites": {
								Description: "A list of accepted cipher suites.",
								Type:        pluginsdk.TypeList,
								Computed:    true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
								},
							},

							"min_protocol_version": {
								Description: "The minimum TLS version.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"http2_enabled": {
					Description: "Whether HTTP2 is enabled on the Application Gateway resource.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"force_firewall_policy_association": {
					Description: "Whether the Firewall Policy is associated with the Application Gateway.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"probe": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"host": {
								Description: "The Hostname used for this Probe.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"id": {
								Description: "The ID of the Probe.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"interval": {
								Description: "The Interval between two consecutive probes in seconds.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},

							"match": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"body": {
											Description: "A snippet from the Response Body which must be present in the Response.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},

										"status_code": {
											Description: "A list of allowed status codes for this Health Probe.",
											Type:        pluginsdk.TypeList,
											Computed:    true,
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
								Computed:    true,
							},

							"name": {
								Description: "The Name of the Probe.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"path": {
								Description: "The Path used for this Probe.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"pick_host_name_from_backend_http_settings": {
								Description: "Whether the host header is picked from the backend HTTP settings.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},

							"port": {
								Description: "Custom port which is used for probing the backend servers.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},

							"protocol": {
								Description: "The Protocol used for this Probe.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"proxy_protocol_header_enabled": {
								Description: "Whether the proxy protocol header is enabled for this Probe.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},

							"timeout": {
								Description: "The Timeout used for this Probe, indicating when a probe becomes unhealthy.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},

							"unhealthy_threshold": {
								Description: "The Unhealthy Threshold for this Probe, which indicates the amount of retries which will be attempted before a node is deemed unhealthy.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},
						},
					},
				},

				"rewrite_rule_set": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "Unique name of the Rewrite Rule Set.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"rewrite_rule": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"name": {
											Description: "Unique name of the Rewrite Rule.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},

										"rule_sequence": {
											Description: "Rule sequence of the Rewrite Rule that determines the order of execution in a set.",
											Type:        pluginsdk.TypeInt,
											Computed:    true,
										},

										"condition": {
											Type:     pluginsdk.TypeList,
											Computed: true,
											Elem: &pluginsdk.Resource{
												Schema: map[string]*pluginsdk.Schema{
													"variable": {
														Description: "The [variable](https://learn.microsoft.com/azure/application-gateway/rewrite-http-headers#server-variables) of the condition.",
														Type:        pluginsdk.TypeString,
														Computed:    true,
													},
													"pattern": {
														Description: "The pattern, either fixed string or regular expression, that evaluates the truthfulness of the condition.",
														Type:        pluginsdk.TypeString,
														Computed:    true,
													},
													"ignore_case": {
														Description: "Whether a case insensitive comparison is performed.",
														Type:        pluginsdk.TypeBool,
														Computed:    true,
													},
													"negate": {
														Description: "Whether the result of the condition evaluation is negated.",
														Type:        pluginsdk.TypeBool,
														Computed:    true,
													},
												},
											},
										},

										"request_header_configuration": {
											Type:     pluginsdk.TypeList,
											Computed: true,
											Elem: &pluginsdk.Resource{
												Schema: map[string]*pluginsdk.Schema{
													"header_name": {
														Description: "Header name of the header configuration.",
														Type:        pluginsdk.TypeString,
														Computed:    true,
													},
													"header_value": {
														Description: "Header value of the header configuration.",
														Type:        pluginsdk.TypeString,
														Computed:    true,
													},
												},
											},
										},

										"response_header_configuration": {
											Type:     pluginsdk.TypeList,
											Computed: true,
											Elem: &pluginsdk.Resource{
												Schema: map[string]*pluginsdk.Schema{
													"header_name": {
														Description: "Header name of the header configuration.",
														Type:        pluginsdk.TypeString,
														Computed:    true,
													},
													"header_value": {
														Description: "Header value of the header configuration.",
														Type:        pluginsdk.TypeString,
														Computed:    true,
													},
												},
											},
										},

										"url": {
											Type:     pluginsdk.TypeList,
											Computed: true,
											Elem: &pluginsdk.Resource{
												Schema: map[string]*pluginsdk.Schema{
													"path": {
														Description: "The URL path to rewrite.",
														Type:        pluginsdk.TypeString,
														Computed:    true,
													},
													"query_string": {
														Description: "The query string to rewrite.",
														Type:        pluginsdk.TypeString,
														Computed:    true,
													},

													"components": {
														Description: "The components used to rewrite the URL.",
														Type:        pluginsdk.TypeString,
														Computed:    true,
													},

													"reroute": {
														Description: "Whether the URL path map is reevaluated after this rewrite has been applied.",
														Type:        pluginsdk.TypeBool,
														Computed:    true,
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

				"ssl_certificate": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The Name of the SSL certificate that is unique within this Application Gateway.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"key_vault_secret_id": {
								Description: "The Secret ID of (base-64 encoded unencrypted PFX) the `Secret` or `Certificate` object stored in Azure KeyVault.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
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
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The name of the Trusted Client Certificate in use.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"id": {
								Description: "The ID of the Trusted Client Certificate in use.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"data": {
								Description: "The content of the Trusted Client Certificate in use.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"ssl_profile": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The name of the SSL Profile that is unique within this Application Gateway.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"client_authentication_mode": {
								Description: "The client authentication mode used by the SSL Profile.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"trusted_client_certificate_names": {
								Description: "The names of the Trusted Client Certificates that will be used to authenticate requests from clients.",
								Type:        pluginsdk.TypeList,
								Computed:    true,
								Elem: &pluginsdk.Schema{
									Type: pluginsdk.TypeString,
								},
							},

							"verify_client_certificate_issuer_dn": {
								Description: "Whether the client certificate issuer DN will be verified.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},

							"verify_client_certificate_revocation": {
								Description: "The method used to check client certificate revocation status.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"ssl_policy": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"disabled_protocols": {
											Description: "A list of SSL Protocols which are disabled on this Application Gateway.",
											Type:        pluginsdk.TypeList,
											Computed:    true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeString,
											},
										},

										"policy_type": {
											Description: "The Type of the Policy.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},

										"policy_name": {
											Description: "The Name of the Policy.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},

										"cipher_suites": {
											Description: "A list of accepted cipher suites.",
											Type:        pluginsdk.TypeList,
											Computed:    true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeString,
											},
										},

										"min_protocol_version": {
											Description: "The minimum TLS version.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
									},
								},
							},

							"id": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},
						},
					},
				},

				"url_path_map": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Description: "The Name of the URL Path Map.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"default_backend_address_pool_name": {
								Description: "The Name of the Default Backend Address Pool which is used for this URL Path Map.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"default_backend_http_settings_name": {
								Description: "The Name of the Default Backend HTTP Settings Collection which is used for this URL Path Map.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"default_redirect_configuration_name": {
								Description: "The Name of the Default Redirect Configuration which is used for this URL Path Map.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"default_rewrite_rule_set_name": {
								Description: "The Name of the Default Rewrite Rule Set which is used for this URL Path Map.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"path_rule": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"name": {
											Description: "The Name of the Path Rule.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},

										"paths": {
											Description: "A list of Paths used in this Path Rule.",
											Type:        pluginsdk.TypeList,
											Computed:    true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeString,
											},
										},

										"backend_address_pool_name": {
											Description: "The Name of the Backend Address Pool used for this Path Rule.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},

										"backend_http_settings_name": {
											Description: "The Name of the Backend HTTP Settings Collection used for this Path Rule.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},

										"redirect_configuration_name": {
											Description: "The Name of a Redirect Configuration used for this Path Rule.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},

										"rewrite_rule_set_name": {
											Description: "The Name of the Rewrite Rule Set which is used for this Path Rule.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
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
											Description: "The ID of the Web Application Firewall Policy which is used as an HTTP Listener for this Path Rule.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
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
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"enabled": {
								Description: "Whether the Web Application Firewall is enabled.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},

							"firewall_mode": {
								Description: "The Web Application Firewall Mode.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"rule_set_type": {
								Description: "The Type of the Rule Set used for this Web Application Firewall.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"rule_set_version": {
								Description: "The Version of the Rule Set used for this Web Application Firewall.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
							"file_upload_limit_mb": {
								Description: "The File Upload Limit in MB.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},
							"request_body_check": {
								Description: "Whether Request Body Inspection is enabled.",
								Type:        pluginsdk.TypeBool,
								Computed:    true,
							},
							"max_request_body_size_kb": {
								Description: "The Maximum Request Body Size in KB.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},
							"disabled_rule_group": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"rule_group_name": {
											Description: "The rule group where specific rules are disabled.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},

										"rules": {
											Description: "A list of rules which will be disabled in that group.",
											Type:        pluginsdk.TypeList,
											Computed:    true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeInt,
											},
										},
									},
								},
							},
							"exclusion": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"match_variable": {
											Description: "Match variable of the exclusion rule.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},

										"selector_match_operator": {
											Description: "Operator which will be used to search in the variable content.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
										"selector": {
											Description: "String value which will be used for the filter operation.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
									},
								},
							},
						},
					},
				},

				"firewall_policy_id": {
					Description: "The ID of the Web Application Firewall Policy.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"custom_error_configuration": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"status_code": {
								Description: "Status code of the Application Gateway custom error.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"custom_error_page_url": {
								Description: "Error page URL of the Application Gateway custom error.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"id": {
								Description: "The ID of the Custom Error Configuration.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},
						},
					},
				},

				"location": commonschema.LocationComputed(),

				"identity": commonschema.SystemAssignedUserAssignedIdentityComputed(),

				"zones": commonschema.ZonesMultipleComputed(),

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceApplicationGatewayRead(d *pluginsdk.ResourceData, meta any) error {
	client := appgatewayclient.From(meta).ApplicationGateways
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := applicationgateways.NewApplicationGatewayID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))
	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.ApplicationGatewayName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("zones", zones.FlattenUntyped(model.Zones))
		d.Set("location", location.NormalizeNilable(model.Location))

		identityFlattened, err := identity.FlattenSystemAndUserAssignedMap(model.Identity)
		if err != nil {
			return fmt.Errorf("flattening `identity`: %+v", err)
		}
		if err = d.Set("identity", identityFlattened); err != nil {
			return fmt.Errorf("setting `identity`: %+v", err)
		}

		if props := model.Properties; props != nil {
			if err = d.Set("trusted_root_certificate", flattenApplicationGatewayTrustedRootCertificates(props.TrustedRootCertificates, d)); err != nil {
				return fmt.Errorf("setting `trusted_root_certificate`: %+v", err)
			}

			if setErr := d.Set("backend_address_pool", flattenApplicationGatewayBackendAddressPools(props.BackendAddressPools)); setErr != nil {
				return fmt.Errorf("setting `backend_address_pool`: %+v", setErr)
			}

			backendHttpSettings, err := flattenApplicationGatewayBackendHTTPSettings(props.BackendHTTPSettingsCollection)
			if err != nil {
				return fmt.Errorf("flattening `backend_http_settings`: %+v", err)
			}
			if setErr := d.Set("backend_http_settings", backendHttpSettings); setErr != nil {
				return fmt.Errorf("setting `backend_http_settings`: %+v", setErr)
			}

			backendSettings, err := flattenApplicationGatewayBackendSettings(props.BackendSettingsCollection)
			if err != nil {
				return fmt.Errorf("flattening `backend`: %+v", err)
			}
			if setErr := d.Set("backend", backendSettings); setErr != nil {
				return fmt.Errorf("setting `backend`: %+v", setErr)
			}

			if setErr := d.Set("ssl_policy", flattenApplicationGatewaySslPolicy(props.SslPolicy)); setErr != nil {
				return fmt.Errorf("setting `ssl_policy`: %+v", setErr)
			}

			d.Set("http2_enabled", props.EnableHTTP2)
			d.Set("fips_enabled", props.EnableFips)
			d.Set("force_firewall_policy_association", props.ForceFirewallPolicyAssociation)

			httpListeners, err := flattenApplicationGatewayHTTPListeners(props.HTTPListeners)
			if err != nil {
				return fmt.Errorf("flattening `http_listener`: %+v", err)
			}
			if setErr := d.Set("http_listener", httpListeners); setErr != nil {
				return fmt.Errorf("setting `http_listener`: %+v", setErr)
			}

			listeners, err := flattenApplicationGatewayListeners(props.Listeners)
			if err != nil {
				return fmt.Errorf("flattening `listener`: %+v", err)
			}
			if setErr := d.Set("listener", listeners); setErr != nil {
				return fmt.Errorf("setting `listener`: %+v", setErr)
			}

			if setErr := d.Set("frontend_port", flattenApplicationGatewayFrontendPorts(props.FrontendPorts)); setErr != nil {
				return fmt.Errorf("setting `frontend_port`: %+v", setErr)
			}

			frontendIPConfigurations, err := flattenApplicationGatewayFrontendIPConfigurations(props.FrontendIPConfigurations)
			if err != nil {
				return fmt.Errorf("flattening `frontend IP configuration`: %+v", err)
			}
			if setErr := d.Set("frontend_ip_configuration", frontendIPConfigurations); setErr != nil {
				return fmt.Errorf("setting `frontend_ip_configuration`: %+v", setErr)
			}

			if setErr := d.Set("gateway_ip_configuration", flattenApplicationGatewayIPConfigurations(props.GatewayIPConfigurations)); setErr != nil {
				return fmt.Errorf("setting `gateway_ip_configuration`: %+v", setErr)
			}

			if setErr := d.Set("global", flattenApplicationGatewayGlobalConfiguration(props.GlobalConfiguration)); setErr != nil {
				return fmt.Errorf("setting `global`: %+v", setErr)
			}

			if setErr := d.Set("private_endpoint_connection", flattenApplicationGatewayPrivateEndpoints(props.PrivateEndpointConnections)); setErr != nil {
				return fmt.Errorf("setting `private_endpoint_connection`: %+v", setErr)
			}

			if setErr := d.Set("private_link_configuration", flattenApplicationGatewayPrivateLinkConfigurations(props.PrivateLinkConfigurations)); setErr != nil {
				return fmt.Errorf("setting `private_link_configuration`: %+v", setErr)
			}

			if setErr := d.Set("probe", flattenApplicationGatewayProbes(props.Probes)); setErr != nil {
				return fmt.Errorf("setting `probe`: %+v", setErr)
			}

			requestRoutingRules, err := flattenApplicationGatewayRequestRoutingRules(props.RequestRoutingRules)
			if err != nil {
				return fmt.Errorf("flattening `request_routing_rule`: %+v", err)
			}
			if setErr := d.Set("request_routing_rule", requestRoutingRules); setErr != nil {
				return fmt.Errorf("setting `request_routing_rule`: %+v", setErr)
			}

			routingRules, err := flattenApplicationGatewayRoutingRules(props.RoutingRules)
			if err != nil {
				return fmt.Errorf("flattening `routing_rule`: %+v", err)
			}
			if setErr := d.Set("routing_rule", routingRules); setErr != nil {
				return fmt.Errorf("setting `routing_rule`: %+v", setErr)
			}

			redirectConfigurations, err := flattenApplicationGatewayRedirectConfigurations(props.RedirectConfigurations)
			if err != nil {
				return fmt.Errorf("flattening `redirect configuration`: %+v", err)
			}
			if setErr := d.Set("redirect_configuration", redirectConfigurations); setErr != nil {
				return fmt.Errorf("setting `redirect_configuration`: %+v", setErr)
			}

			if setErr := d.Set("rewrite_rule_set", flattenApplicationGatewayRewriteRuleSets(props.RewriteRuleSets)); setErr != nil {
				return fmt.Errorf("setting `rewrite_rule_set`: %+v", setErr)
			}

			if setErr := d.Set("sku", flattenApplicationGatewaySku(props.Sku)); setErr != nil {
				return fmt.Errorf("setting `sku`: %+v", setErr)
			}

			if setErr := d.Set("autoscale_configuration", flattenApplicationGatewayAutoscaleConfiguration(props.AutoscaleConfiguration)); setErr != nil {
				return fmt.Errorf("setting `autoscale_configuration`: %+v", setErr)
			}

			if setErr := d.Set("ssl_certificate", flattenApplicationGatewaySslCertificates(props.SslCertificates, d)); setErr != nil {
				return fmt.Errorf("setting `ssl_certificate`: %+v", setErr)
			}

			if setErr := d.Set("trusted_client_certificate", flattenApplicationGatewayTrustedClientCertificates(props.TrustedClientCertificates)); setErr != nil {
				return fmt.Errorf("setting `trusted_client_certificate`: %+v", setErr)
			}

			sslProfiles, err := flattenApplicationGatewaySslProfiles(props.SslProfiles)
			if err != nil {
				return fmt.Errorf("flattening `ssl_profile`: %+v", err)
			}
			if setErr := d.Set("ssl_profile", sslProfiles); setErr != nil {
				return fmt.Errorf("setting `ssl_profile`: %+v", setErr)
			}

			if setErr := d.Set("custom_error_configuration", flattenApplicationGatewayCustomErrorConfigurations(props.CustomErrorConfigurations)); setErr != nil {
				return fmt.Errorf("setting `custom_error_configuration`: %+v", setErr)
			}

			urlPathMaps, err := flattenApplicationGatewayURLPathMaps(props.UrlPathMaps)
			if err != nil {
				return fmt.Errorf("flattening `url_path_map`: %+v", err)
			}
			if setErr := d.Set("url_path_map", urlPathMaps); setErr != nil {
				return fmt.Errorf("setting `url_path_map`: %+v", setErr)
			}

			if setErr := d.Set("waf_configuration", flattenApplicationGatewayWafConfig(props.WebApplicationFirewallConfiguration)); setErr != nil {
				return fmt.Errorf("setting `waf_configuration`: %+v", setErr)
			}

			firewallPolicyId := ""
			if props.FirewallPolicy != nil && props.FirewallPolicy.Id != nil {
				firewallPolicyId = *props.FirewallPolicy.Id
				policyId, err := webapplicationfirewallpolicies.ParseApplicationGatewayWebApplicationFirewallPolicyIDInsensitively(firewallPolicyId)
				if err == nil {
					firewallPolicyId = policyId.ID()
				}
			}
			d.Set("firewall_policy_id", firewallPolicyId)
		}
		return tags.FlattenAndSet(d, model.Tags)
	}
	return nil
}
