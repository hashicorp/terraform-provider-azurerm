// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package network_interface

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/tags"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/networkinterfaces"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	networkclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/network/helpers"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Network Interface.",
		Read:        dataSourceNetworkInterfaceRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of the Network Interface.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": {
					Description: "The location of the specified Network Interface.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"auxiliary_mode": {
					Description: "The auxiliary mode used to enable network high-performance feature on Network Virtual Appliances (NVAs).",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"auxiliary_sku": {
					Description: "The SKU used for the network high-performance feature on Network Virtual Appliances (NVAs).",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"edge_zone": commonschema.EdgeZoneComputed(),

				"network_security_group_id": {
					Description: "The ID of the Network Security Group associated to the specified Network Interface.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"mac_address": {
					Description: "The MAC address used by the specified Network Interface.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"virtual_machine_id": {
					Description: "The ID of the Virtual Machine that the specified Network Interface is attached to.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"ip_configuration": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"name": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},

							"subnet_id": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},

							"private_ip_address": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},

							"private_ip_address_version": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},

							"private_ip_address_allocation": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},

							"public_ip_address_id": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},

							"application_gateway_backend_address_pools_ids": {
								Type:     pluginsdk.TypeSet,
								Computed: true,
								Set:      pluginsdk.HashString,
								Elem:     &pluginsdk.Schema{Type: pluginsdk.TypeString},
							},

							"load_balancer_backend_address_pools_ids": {
								Type:     pluginsdk.TypeSet,
								Computed: true,
								Set:      pluginsdk.HashString,
								Elem:     &pluginsdk.Schema{Type: pluginsdk.TypeString},
							},

							"load_balancer_inbound_nat_rules_ids": {
								Type:     pluginsdk.TypeSet,
								Computed: true,
								Set:      pluginsdk.HashString,
								Elem:     &pluginsdk.Schema{Type: pluginsdk.TypeString},
							},

							"application_security_group_ids": {
								Type:     pluginsdk.TypeSet,
								Computed: true,
								Set:      pluginsdk.HashString,
								Elem:     &pluginsdk.Schema{Type: pluginsdk.TypeString},
							},

							"primary": {
								Type:     pluginsdk.TypeBool,
								Computed: true,
							},

							"gateway_load_balancer_frontend_ip_configuration_id": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},
						},
					},
				},

				"internal_domain_name_suffix": {
					Description: "Even if `internal_dns_name_label` is not specified, a DNS entry is created for the primary NIC of the VM.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"dns_servers": {
					Description: "The list of DNS servers used by the specified Network Interface.",
					Type:        pluginsdk.TypeSet,
					Computed:    true,
					Set:         pluginsdk.HashString,
					Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
				},

				"internal_dns_name_label": {
					Description: "The internal DNS name label of the specified Network Interface.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"applied_dns_servers": {
					Description: "List of DNS servers applied to the specified Network Interface.",
					Type:        pluginsdk.TypeSet,
					Computed:    true,
					Set:         pluginsdk.HashString,
					Elem:        &pluginsdk.Schema{Type: pluginsdk.TypeString},
				},

				"accelerated_networking_enabled": {
					Description: "Whether accelerated networking is set on the specified Network Interface.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"ip_forwarding_enabled": {
					Description: "Indicate if IP forwarding is set on the specified Network Interface.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"private_ip_address": {
					Description: "The primary private IP address associated to the specified Network Interface.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"private_ip_addresses": {
					Description: "The list of private IP addresses associates to the specified Network Interface.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceNetworkInterfaceRead(d *pluginsdk.ResourceData, meta any) error {
	client := networkclient.From(meta).NetworkInterfaces
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := commonids.NewNetworkInterfaceID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))
	resp, err := client.Get(ctx, id, networkinterfaces.DefaultGetOperationOptions())
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.NetworkInterfaceName)
	d.Set("resource_group_name", id.ResourceGroupName)

	model := resp.Model
	if model == nil {
		return fmt.Errorf("retrieving %s: `model` was nil", id)
	}

	if loc := model.Location; loc != nil {
		d.Set("location", location.Normalize(*loc))
	}
	d.Set("edge_zone", helpers.FlattenEdgeZoneModel(model.ExtendedLocation))

	if props := model.Properties; props != nil {
		d.Set("mac_address", props.MacAddress)

		privateIpAddress := ""
		privateIpAddresses := make([]any, 0)
		if configs := props.IPConfigurations; configs != nil {
			for _, config := range *configs {
				if config.Properties == nil {
					continue
				}
				if config.Properties.PrivateIPAddress == nil {
					continue
				}

				ipAddress := *config.Properties.PrivateIPAddress
				if privateIpAddress == "" {
					privateIpAddress = ipAddress
				}

				privateIpAddresses = append(privateIpAddresses, ipAddress)
			}
		}
		d.Set("private_ip_address", privateIpAddress)
		if err := d.Set("private_ip_addresses", privateIpAddresses); err != nil {
			return fmt.Errorf("setting `private_ip_addresses`: %+v", err)
		}

		if err := d.Set("ip_configuration", flattenNetworkInterfaceIPConfigurations(props.IPConfigurations)); err != nil {
			return fmt.Errorf("setting `ip_configuration`: %+v", err)
		}

		virtualMachineId := ""
		if props.VirtualMachine != nil && props.VirtualMachine.Id != nil {
			virtualMachineId = *props.VirtualMachine.Id
		}
		d.Set("virtual_machine_id", virtualMachineId)

		d.Set("auxiliary_mode", pointer.FromEnum(props.AuxiliaryMode))

		d.Set("auxiliary_sku", pointer.FromEnum(props.AuxiliarySku))

		var appliedDNSServers []string
		var dnsServers []string
		internalDomainNameSuffix := ""
		if dnsSettings := props.DnsSettings; dnsSettings != nil {
			if s := dnsSettings.AppliedDnsServers; s != nil {
				appliedDNSServers = *s
			}

			if s := dnsSettings.DnsServers; s != nil {
				dnsServers = *s
			}

			internalDomainNameSuffix = pointer.From(dnsSettings.InternalDomainNameSuffix)

			d.Set("internal_dns_name_label", dnsSettings.InternalDnsNameLabel)
		}

		networkSecurityGroupId := ""
		if props.NetworkSecurityGroup != nil && props.NetworkSecurityGroup.Id != nil {
			networkSecurityGroupId = *props.NetworkSecurityGroup.Id
		}
		d.Set("network_security_group_id", networkSecurityGroupId)

		d.Set("applied_dns_servers", appliedDNSServers)
		d.Set("dns_servers", dnsServers)
		d.Set("internal_domain_name_suffix", internalDomainNameSuffix)
		d.Set("ip_forwarding_enabled", props.EnableIPForwarding)
		d.Set("accelerated_networking_enabled", props.EnableAcceleratedNetworking)
	}

	return tags.FlattenAndSet(d, model.Tags)
}
