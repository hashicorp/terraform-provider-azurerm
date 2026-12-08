// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_external_auth

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/externalauths"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/hcpopenshiftclusters"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) flatten(metadata sdk.ResourceMetaData, id externalauths.ExternalAuthId, model externalauths.ExternalAuth) error {
	state, err := flattenHcpOpenShiftExternalAuth(id, model)
	if err != nil {
		return err
	}
	if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, &id); err != nil {
		return err
	}
	return metadata.Encode(state)
}

func flattenHcpOpenShiftExternalAuth(id externalauths.ExternalAuthId, input externalauths.ExternalAuth) (*RedHatHcpOpenShiftExternalAuthModel, error) {
	if input.Properties == nil {
		return nil, fmt.Errorf("retrieving %s: `properties` was nil", id)
	}
	parent := hcpopenshiftclusters.NewHcpOpenShiftClusterID(id.SubscriptionId, id.ResourceGroupName, id.HcpOpenShiftClusterName)
	properties := input.Properties
	state := &RedHatHcpOpenShiftExternalAuthModel{
		Name:      id.ExternalAuthName,
		ClusterId: parent.ID(),
		Issuer: []HcpOpenShiftExternalAuthIssuer{
			{
				Url:       properties.Issuer.Url,
				Audiences: properties.Issuer.Audiences,
				Ca:        pointer.From(properties.Issuer.Ca),
			},
		},
	}
	username := properties.Claim.Mappings.Username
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
	if groups := properties.Claim.Mappings.Groups; groups != nil {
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
	for _, rule := range pointer.From(properties.Claim.ValidationRules) {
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
	state.Claim = []HcpOpenShiftExternalAuthClaim{claim}
	for _, client := range pointer.From(properties.Clients) {
		state.Clients = append(state.Clients, HcpOpenShiftExternalAuthClient{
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
	return state, nil
}
