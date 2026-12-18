// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package private_dns_resolver_forwarding_rule

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/dnsresolver/2022-07-01/dnsforwardingrulesets"
	"github.com/hashicorp/go-azure-sdk/resource-manager/dnsresolver/2022-07-01/forwardingrules"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	privatednsresolverclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/privatednsresolver/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

type PrivateDNSResolverForwardingRuleDataSourceModel struct {
	Name                   string                 `tfschema:"name"`
	DnsForwardingRulesetId string                 `tfschema:"dns_forwarding_ruleset_id"`
	DomainName             string                 `tfschema:"domain_name"`
	Enabled                bool                   `tfschema:"enabled"`
	Metadata               map[string]string      `tfschema:"metadata"`
	TargetDnsServers       []TargetDnsServerModel `tfschema:"target_dns_servers"`
}

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

func (r DataSource) ResourceType() string {
	return "azurerm_private_dns_resolver_forwarding_rule"
}

func (r DataSource) Description() string {
	return "Gets information about an existing Private DNS Resolver Forwarding Rule."
}

func (r DataSource) ModelObject() any {
	return &PrivateDNSResolverForwardingRuleModel{}
}

func (r DataSource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return forwardingrules.ValidateForwardingRuleID
}

func (r DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "Name of the Private DNS Resolver Forwarding Rule.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"dns_forwarding_ruleset_id": {
			Description:  "ID of the Private DNS Resolver Forwarding Ruleset.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: dnsforwardingrulesets.ValidateDnsForwardingRulesetID,
		},
	}
}

func (r DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"domain_name": {
			Description: "The domain name for the Private DNS Resolver Forwarding Rule.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"target_dns_servers": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"ip_address": {
						Description: "The DNS server IP address.",
						Type:        pluginsdk.TypeString,
						Computed:    true,
					},

					"port": {
						Description: "The DNS server port.",
						Type:        pluginsdk.TypeInt,
						Computed:    true,
					},
				},
			},
		},

		"enabled": {
			Description: "Whether the Private DNS Resolver Forwarding Rule is enabled.",
			Type:        pluginsdk.TypeBool,
			Computed:    true,
		},

		"metadata": {
			Description: "The metadata attached to the Private DNS Resolver Forwarding Rule.",
			Type:        pluginsdk.TypeMap,
			Computed:    true,
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
			},
		},
	}
}

func (r DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := privatednsresolverclient.From(metadata.Client).ForwardingRulesClient

			var state PrivateDNSResolverForwardingRuleDataSourceModel
			if err := metadata.Decode(&state); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			dnsForwardingRulesetId, err := forwardingrules.ParseDnsForwardingRulesetID(state.DnsForwardingRulesetId)
			if err != nil {
				return err
			}

			id := forwardingrules.NewForwardingRuleID(
				dnsForwardingRulesetId.SubscriptionId,
				dnsForwardingRulesetId.ResourceGroupName,
				dnsForwardingRulesetId.DnsForwardingRulesetName,
				state.Name,
			)
			resp, err := client.Get(ctx, id)
			if err != nil {
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			model := resp.Model
			if model == nil {
				return fmt.Errorf("retrieving %s: model was nil", id)
			}

			properties := &model.Properties
			state.DomainName = properties.DomainName

			state.Enabled = false
			if properties.ForwardingRuleState != nil && *properties.ForwardingRuleState == forwardingrules.ForwardingRuleStateEnabled {
				state.Enabled = true
			}

			if properties.Metadata != nil {
				state.Metadata = *properties.Metadata
			}

			state.TargetDnsServers = flattenTargetDnsServerModel(&properties.TargetDnsServers)

			metadata.SetID(id)

			return metadata.Encode(&state)
		},
	}
}
