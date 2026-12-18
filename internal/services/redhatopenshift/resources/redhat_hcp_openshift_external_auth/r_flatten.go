// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_external_auth

import (
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/externalauths"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/hcpopenshiftclusters"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) flatten(metadata sdk.ResourceMetaData, id externalauths.ExternalAuthId, model *externalauths.ExternalAuth) error {
	parent := hcpopenshiftclusters.NewHcpOpenShiftClusterID(id.SubscriptionId, id.ResourceGroupName, id.HcpOpenShiftClusterName)
	state := RedHatHcpOpenShiftExternalAuthModel{
		Name:      id.ExternalAuthName,
		ClusterId: parent.ID(),
	}

	if model != nil {
		if props := model.Properties; props != nil {
			state.Issuer = flattenHcpOpenShiftExternalAuthIssuer(props.Issuer)
			state.Claim = flattenHcpOpenShiftExternalAuthClaim(props.Claim)
			state.Clients = flattenHcpOpenShiftExternalAuthClients(props.Clients)
		}
	}

	if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, &id); err != nil {
		return err
	}

	return metadata.Encode(&state)
}

func flattenHcpOpenShiftExternalAuthIssuer(input externalauths.TokenIssuerProfile) []HcpOpenShiftExternalAuthIssuer {
	return []HcpOpenShiftExternalAuthIssuer{
		{
			Url:            input.Url,
			Audiences:      input.Audiences,
			CertificatePem: pointer.From(input.Ca),
		},
	}
}

func flattenHcpOpenShiftExternalAuthClaim(input externalauths.ExternalAuthClaimProfile) []HcpOpenShiftExternalAuthClaim {
	username := input.Mappings.Username
	prefixPolicy := ""
	if v := pointer.FromEnum(username.PrefixPolicy); v != string(externalauths.UsernameClaimPrefixPolicyNone) {
		prefixPolicy = v
	}

	mappings := HcpOpenShiftExternalAuthMappings{
		Username: []HcpOpenShiftExternalAuthUsername{
			{
				Claim:        username.Claim,
				Prefix:       pointer.From(username.Prefix),
				PrefixPolicy: prefixPolicy,
			},
		},
	}
	if groups := input.Mappings.Groups; groups != nil {
		mappings.Groups = []HcpOpenShiftExternalAuthGroups{
			{
				Claim:  groups.Claim,
				Prefix: pointer.From(groups.Prefix),
			},
		}
	}

	claim := HcpOpenShiftExternalAuthClaim{
		Mappings: []HcpOpenShiftExternalAuthMappings{mappings},
	}
	for _, rule := range pointer.From(input.ValidationRules) {
		validationRule := HcpOpenShiftExternalAuthValidationRule{
			Type: pointer.FromEnum(rule.Type),
		}
		if rule.RequiredClaim != nil {
			validationRule.RequiredClaim = []HcpOpenShiftExternalAuthRequiredClaim{
				{
					Claim:         rule.RequiredClaim.Claim,
					RequiredValue: rule.RequiredClaim.RequiredValue,
				},
			}
		}
		claim.ValidationRules = append(claim.ValidationRules, validationRule)
	}

	return []HcpOpenShiftExternalAuthClaim{claim}
}

func flattenHcpOpenShiftExternalAuthClients(input *[]externalauths.ExternalAuthClientProfile) []HcpOpenShiftExternalAuthClient {
	var clients []HcpOpenShiftExternalAuthClient
	for _, client := range pointer.From(input) {
		clients = append(clients, HcpOpenShiftExternalAuthClient{
			ClientId:    client.ClientId,
			Type:        string(client.Type),
			ExtraScopes: pointer.From(client.ExtraScopes),
			Component: []HcpOpenShiftExternalAuthClientComponent{
				{
					Name:                client.Component.Name,
					AuthClientNamespace: client.Component.AuthClientNamespace,
				},
			},
		})
	}

	return clients
}
