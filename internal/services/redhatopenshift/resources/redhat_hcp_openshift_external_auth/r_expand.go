// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_external_auth

import (
	"errors"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/externalauths"
)

func expandHcpOpenShiftExternalAuth(input RedHatHcpOpenShiftExternalAuthModel) (*externalauths.ExternalAuth, error) {
	if len(input.Issuer) != 1 || len(input.Claim) != 1 || len(input.Claim[0].Mappings) != 1 || len(input.Claim[0].Mappings[0].Username) != 1 {
		return nil, errors.New("expanding external auth: exactly one `issuer`, `claim`, `claim.mappings` and `claim.mappings.username` block is required")
	}

	issuer := input.Issuer[0]
	mappings := input.Claim[0].Mappings[0]
	username := mappings.Username[0]

	if username.PrefixPolicy == string(externalauths.UsernameClaimPrefixPolicyPrefix) && username.Prefix == "" {
		return nil, errors.New("`claim.0.mappings.0.username.0.prefix` is required when `claim.0.mappings.0.username.0.prefix_policy` is `Prefix`")
	}

	properties := &externalauths.ExternalAuthProperties{
		Issuer: externalauths.TokenIssuerProfile{
			Url:       issuer.Url,
			Audiences: issuer.Audiences,
		},
		Claim: externalauths.ExternalAuthClaimProfile{
			Mappings: externalauths.TokenClaimMappingsProfile{
				Username: externalauths.UsernameClaimProfile{
					Claim:        username.Claim,
					PrefixPolicy: pointer.To(externalauths.UsernameClaimPrefixPolicyNone),
				},
			},
		},
	}

	if issuer.Ca != "" {
		properties.Issuer.Ca = pointer.To(issuer.Ca)
	}

	if username.Prefix != "" {
		properties.Claim.Mappings.Username.Prefix = pointer.To(username.Prefix)
	}

	if username.PrefixPolicy != "" {
		properties.Claim.Mappings.Username.PrefixPolicy = pointer.ToEnum[externalauths.UsernameClaimPrefixPolicy](username.PrefixPolicy)
	}

	if len(mappings.Groups) > 0 {
		groups := mappings.Groups[0]
		properties.Claim.Mappings.Groups = &externalauths.GroupClaimProfile{
			Claim: groups.Claim,
		}

		if groups.Prefix != "" {
			properties.Claim.Mappings.Groups.Prefix = pointer.To(groups.Prefix)
		}
	}

	rules := make([]externalauths.TokenClaimValidationRule, 0, len(input.Claim[0].ValidationRules))
	for _, rule := range input.Claim[0].ValidationRules {
		if rule.Type == string(externalauths.TokenValidationRuleTypeRequiredClaim) && len(rule.RequiredClaim) != 1 {
			return nil, errors.New("expanding `claim.validation_rule.required_claim`: exactly one block is required when `type` is `RequiredClaim`")
		}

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

	properties.Claim.ValidationRules = &rules

	clients := make([]externalauths.ExternalAuthClientProfile, 0, len(input.Clients))
	for _, client := range input.Clients {
		if len(client.Component) != 1 {
			return nil, errors.New("expanding `client.component`: exactly one block is required")
		}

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

	properties.Clients = &clients

	return &externalauths.ExternalAuth{
		Properties: properties,
	}, nil
}
