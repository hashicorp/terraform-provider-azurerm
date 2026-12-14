// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_external_auth

func (r Resource) ModelObject() any {
	return &RedHatHcpOpenShiftExternalAuthModel{}
}

type RedHatHcpOpenShiftExternalAuthModel struct {
	Name      string                           `tfschema:"name"`
	ClusterId string                           `tfschema:"redhat_hcp_openshift_cluster_id"`
	Issuer    []HcpOpenShiftExternalAuthIssuer `tfschema:"issuer"`
	Claim     []HcpOpenShiftExternalAuthClaim  `tfschema:"claim"`
	Clients   []HcpOpenShiftExternalAuthClient `tfschema:"client"`
}

type HcpOpenShiftExternalAuthIssuer struct {
	Url            string   `tfschema:"url"`
	Audiences      []string `tfschema:"audiences"`
	CertificatePem string   `tfschema:"certificate_pem"`
}

type HcpOpenShiftExternalAuthClaim struct {
	Mappings        []HcpOpenShiftExternalAuthMappings       `tfschema:"mappings"`
	ValidationRules []HcpOpenShiftExternalAuthValidationRule `tfschema:"validation_rule"`
}

type HcpOpenShiftExternalAuthMappings struct {
	Username []HcpOpenShiftExternalAuthUsername `tfschema:"username"`
	Groups   []HcpOpenShiftExternalAuthGroups   `tfschema:"groups"`
}

type HcpOpenShiftExternalAuthUsername struct {
	Claim        string `tfschema:"claim"`
	Prefix       string `tfschema:"prefix"`
	PrefixPolicy string `tfschema:"prefix_policy"`
}

type HcpOpenShiftExternalAuthGroups struct {
	Claim  string `tfschema:"claim"`
	Prefix string `tfschema:"prefix"`
}

type HcpOpenShiftExternalAuthValidationRule struct {
	Type          string                                  `tfschema:"type"`
	RequiredClaim []HcpOpenShiftExternalAuthRequiredClaim `tfschema:"required_claim"`
}

type HcpOpenShiftExternalAuthRequiredClaim struct {
	Claim         string `tfschema:"claim"`
	RequiredValue string `tfschema:"required_value"`
}

type HcpOpenShiftExternalAuthClient struct {
	ClientId    string                                    `tfschema:"client_id"`
	Type        string                                    `tfschema:"type"`
	ExtraScopes []string                                  `tfschema:"extra_scopes"`
	Component   []HcpOpenShiftExternalAuthClientComponent `tfschema:"component"`
}

type HcpOpenShiftExternalAuthClientComponent struct {
	Name                string `tfschema:"name"`
	AuthClientNamespace string `tfschema:"auth_client_namespace"`
}
