// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package palo_alto_local_rulestack

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/paloaltonetworks/2025-10-08/localrulestackresources"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	paloaltoclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/paloalto/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/paloalto/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

type LocalRulestackDataSourceModel struct {
	Name                       string `tfschema:"name"`
	ResourceGroupName          string `tfschema:"resource_group_name"`
	Location                   string `tfschema:"location"`
	AntiSpywareProfile         string `tfschema:"anti_spyware_profile"`
	AntiVirusProfile           string `tfschema:"anti_virus_profile"`
	DNSSubscription            string `tfschema:"dns_subscription"`
	FileBlockingProfile        string `tfschema:"file_blocking_profile"`
	URLFilteringProfile        string `tfschema:"url_filtering_profile"`
	VulnerabilityProfile       string `tfschema:"vulnerability_profile"`
	OutboundTrustCertificate   string `tfschema:"outbound_trust_certificate"`
	OutboundUnTrustCertificate string `tfschema:"outbound_untrust_certificate"`
	Description                string `tfschema:"description"`
}

func (l DataSource) ResourceType() string {
	return "azurerm_palo_alto_local_rulestack"
}

func (l DataSource) Description() string {
	return "Use this data source to access information about an existing Palo Alto Networks Rulestack."
}

func (l DataSource) ModelObject() any {
	return &LocalRulestackDataSourceModel{}
}

func (l DataSource) Arguments() map[string]*schema.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description:  "The name of this Palo Alto Networks Rulestack.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validate.LocalRuleStackName,
		},

		"resource_group_name": commonschema.ResourceGroupNameForDataSource(),
	}
}

func (l DataSource) Attributes() map[string]*schema.Schema {
	return map[string]*pluginsdk.Schema{
		"location": commonschema.LocationComputed(),

		"vulnerability_profile": {
			Description: "The Vulnerability Profile used by the Palo Alto Networks Rulestack.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"anti_spyware_profile": {
			Description: "The Anti-Spyware setting used by the Palo Alto Networks Rulestack.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"anti_virus_profile": {
			Description: "The Anti-Virus setting used by the Palo Alto Networks Rulestack.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"url_filtering_profile": {
			Description: "The URL Filtering Profile used by the Palo Alto Networks Rulestack.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"file_blocking_profile": {
			Description: "The File Blocking Profile used by the Palo Alto Networks Rulestack.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"dns_subscription": {
			Description: "The DNS Subscription setting used by the Palo Alto Networks Rulestack.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"outbound_trust_certificate": {
			Description: "The trusted egress decryption profile data for the Palo Alto Networks Rulestack.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"outbound_untrust_certificate": {
			Description: "The untrusted egress decryption profile data for the Palo Alto Networks Rulestack.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"description": {
			Description: "The description of the Palo Alto Networks Rulestack.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}

func (l DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := paloaltoclient.From(metadata.Client).LocalRulestackResources

			var state LocalRulestackDataSourceModel
			if err := metadata.Decode(&state); err != nil {
				return err
			}

			id := localrulestackresources.NewLocalRulestackID(account.From(metadata.Client).SubscriptionId, state.ResourceGroupName, state.Name)

			existing, err := client.LocalRulestacksGet(ctx, id)
			if err != nil {
				if response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("%s was not found", id)
				}
				return fmt.Errorf("reading %s: %+v", id, err)
			}

			if model := existing.Model; model != nil {
				state.Location = location.Normalize(model.Location)
				props := model.Properties

				state.Description = pointer.From(props.Description)

				if secServices := props.SecurityServices; secServices != nil {
					state.FileBlockingProfile = pointer.From(secServices.FileBlockingProfile)
					state.AntiVirusProfile = pointer.From(secServices.AntiVirusProfile)
					state.AntiSpywareProfile = pointer.From(secServices.AntiSpywareProfile)
					state.URLFilteringProfile = pointer.From(secServices.UrlFilteringProfile)
					state.VulnerabilityProfile = pointer.From(secServices.VulnerabilityProfile)
					state.DNSSubscription = pointer.From(secServices.DnsSubscription)
					state.OutboundTrustCertificate = pointer.From(secServices.OutboundTrustCertificate)
					state.OutboundUnTrustCertificate = pointer.From(secServices.OutboundUnTrustCertificate)
				}
			}

			metadata.SetID(id)

			return metadata.Encode(&state)
		},
	}
}
