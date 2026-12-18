// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_external_auth

import (
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/externalauths"
)

func expandHcpOpenShiftExternalAuthIssuer(input []HcpOpenShiftExternalAuthIssuer) externalauths.TokenIssuerProfile {
	if len(input) == 0 {
		return externalauths.TokenIssuerProfile{}
	}

	result := externalauths.TokenIssuerProfile{
		Url:       input[0].Url,
		Audiences: input[0].Audiences,
	}

	if input[0].CertificatePem != "" {
		result.Ca = pointer.To(input[0].CertificatePem)
	}

	return result
}

func expandHcpOpenShiftExternalAuthClaim(input []HcpOpenShiftExternalAuthClaim) externalauths.ExternalAuthClaimProfile {
	if len(input) == 0 {
		return externalauths.ExternalAuthClaimProfile{}
	}

	mappings := input[0].Mappings[0]
	username := mappings.Username[0]

	result := externalauths.ExternalAuthClaimProfile{
		Mappings: externalauths.TokenClaimMappingsProfile{
			Username: externalauths.UsernameClaimProfile{
				Claim:        username.Claim,
				PrefixPolicy: pointer.To(externalauths.UsernameClaimPrefixPolicyNone),
			},
		},
	}

	if username.Prefix != "" {
		result.Mappings.Username.Prefix = pointer.To(username.Prefix)
	}

	if username.PrefixPolicy != "" {
		result.Mappings.Username.PrefixPolicy = pointer.ToEnum[externalauths.UsernameClaimPrefixPolicy](username.PrefixPolicy)
	}

	if len(mappings.Groups) > 0 {
		groups := mappings.Groups[0]
		result.Mappings.Groups = &externalauths.GroupClaimProfile{
			Claim: groups.Claim,
		}

		if groups.Prefix != "" {
			result.Mappings.Groups.Prefix = pointer.To(groups.Prefix)
		}
	}

	rules := make([]externalauths.TokenClaimValidationRule, 0, len(input[0].ValidationRules))
	for _, rule := range input[0].ValidationRules {
		validationRule := externalauths.TokenClaimValidationRule{
			Type: pointer.ToEnum[externalauths.TokenValidationRuleType](rule.Type),
		}

		if len(rule.RequiredClaim) > 0 {
			validationRule.RequiredClaim = &externalauths.TokenRequiredClaim{
				Claim:         rule.RequiredClaim[0].Claim,
				RequiredValue: rule.RequiredClaim[0].RequiredValue,
			}
		}

		rules = append(rules, validationRule)
	}

	result.ValidationRules = &rules

	return result
}

func expandHcpOpenShiftExternalAuthClients(input []HcpOpenShiftExternalAuthClient) *[]externalauths.ExternalAuthClientProfile {
	clients := make([]externalauths.ExternalAuthClientProfile, 0, len(input))
	for _, client := range input {
		scopes := append([]string{}, client.ExtraScopes...)
		clients = append(clients, externalauths.ExternalAuthClientProfile{
			ClientId:    client.ClientId,
			Type:        externalauths.ExternalAuthClientType(client.Type),
			ExtraScopes: &scopes,
			Component: externalauths.ExternalAuthClientComponentProfile{
				Name:                client.Component[0].Name,
				AuthClientNamespace: client.Component[0].AuthClientNamespace,
			},
		})
	}

	return &clients
}
