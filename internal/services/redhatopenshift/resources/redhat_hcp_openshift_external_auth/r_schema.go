// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_external_auth

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/externalauths"
	"github.com/hashicorp/go-azure-sdk/resource-manager/redhatopenshift/2026-10-01/hcpopenshiftclusters"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (Resource) CustomizeDiff() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			diff := metadata.ResourceDiff
			const prefixPolicyPath = "claim.0.mappings.0.username.0.prefix_policy"
			const prefixPath = "claim.0.mappings.0.username.0.prefix"
			if diff.NewValueKnown(prefixPolicyPath) && diff.NewValueKnown(prefixPath) {
				if diff.Get(prefixPolicyPath).(string) == string(externalauths.UsernameClaimPrefixPolicyPrefix) && diff.Get(prefixPath).(string) == "" {
					return fmt.Errorf("`%s` is required when `%s` is `Prefix`", prefixPath, prefixPolicyPath)
				}
			}
			const rulesPath = "claim.0.validation_rule"
			if !diff.NewValueKnown(rulesPath + ".#") {
				return nil
			}
			for index := 0; index < diff.Get(rulesPath+".#").(int); index++ {
				typePath := fmt.Sprintf("%s.%d.type", rulesPath, index)
				claimPath := fmt.Sprintf("%s.%d.required_claim", rulesPath, index)
				if !diff.NewValueKnown(typePath) || !diff.NewValueKnown(claimPath+".#") {
					continue
				}
				if diff.Get(typePath).(string) == string(externalauths.TokenValidationRuleTypeRequiredClaim) && diff.Get(claimPath+".#").(int) == 0 {
					return fmt.Errorf("`%s` is required when `%s` is `RequiredClaim`", claimPath, typePath)
				}
			}
			return nil
		},
	}
}

func (r Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},

		"redhat_hcp_openshift_cluster_id": {
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: hcpopenshiftclusters.ValidateHcpOpenShiftClusterID,
		},

		"claim": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MinItems: 1,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{Schema: map[string]*pluginsdk.Schema{
				"mappings": {
					Type:     pluginsdk.TypeList,
					Required: true,
					MinItems: 1,
					MaxItems: 1,
					Elem: &pluginsdk.Resource{Schema: map[string]*pluginsdk.Schema{
						"username": {
							Type:     pluginsdk.TypeList,
							Required: true,
							MinItems: 1,
							MaxItems: 1,
							Elem: &pluginsdk.Resource{Schema: map[string]*pluginsdk.Schema{
								"claim": {
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},
								"prefix": {
									Type:     pluginsdk.TypeString,
									Optional: true,
								},
								"prefix_policy": {
									Type:     pluginsdk.TypeString,
									Optional: true,
									ValidateFunc: validation.StringInSlice([]string{
										string(externalauths.UsernameClaimPrefixPolicyNoPrefix),
										string(externalauths.UsernameClaimPrefixPolicyPrefix),
									}, false),
								},
							}},
						},
						"groups": {
							Type:     pluginsdk.TypeList,
							Optional: true,
							MaxItems: 1,
							Elem: &pluginsdk.Resource{Schema: map[string]*pluginsdk.Schema{
								"claim": {
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},
								"prefix": {
									Type:     pluginsdk.TypeString,
									Optional: true,
								},
							}},
						},
					}},
				},
				"validation_rule": {
					Type:     pluginsdk.TypeList,
					Optional: true,
					Elem: &pluginsdk.Resource{Schema: map[string]*pluginsdk.Schema{
						"type": {
							Type:         pluginsdk.TypeString,
							Required:     true,
							ValidateFunc: validation.StringInSlice(externalauths.PossibleValuesForTokenValidationRuleType(), false),
						},
						"required_claim": {
							Type:     pluginsdk.TypeList,
							Optional: true,
							MaxItems: 1,
							Elem: &pluginsdk.Resource{Schema: map[string]*pluginsdk.Schema{
								"claim": {
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},
								"required_value": {
									Type:         pluginsdk.TypeString,
									Required:     true,
									ValidateFunc: validation.StringIsNotEmpty,
								},
							}},
						},
					}},
				},
			}},
		},

		"issuer": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MinItems: 1,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{Schema: map[string]*pluginsdk.Schema{
				"url": {
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.IsURLWithHTTPS,
				},
				"audiences": {
					Type:     pluginsdk.TypeList,
					Required: true,
					MinItems: 1,
					MaxItems: 10,
					Elem: &pluginsdk.Schema{
						Type:         pluginsdk.TypeString,
						ValidateFunc: validation.StringIsNotEmpty,
					},
				},
				"ca": {
					Type:     pluginsdk.TypeString,
					Optional: true,
				},
			}},
		},

		"client": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			MaxItems: 20,
			Elem: &pluginsdk.Resource{Schema: map[string]*pluginsdk.Schema{
				"client_id": {
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},
				"type": {
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringInSlice(externalauths.PossibleValuesForExternalAuthClientType(), false),
				},
				"extra_scopes": {
					Type:     pluginsdk.TypeList,
					Optional: true,
					Elem: &pluginsdk.Schema{
						Type:         pluginsdk.TypeString,
						ValidateFunc: validation.StringIsNotEmpty,
					},
				},
				"component": {
					Type:     pluginsdk.TypeList,
					Required: true,
					MinItems: 1,
					MaxItems: 1,
					Elem: &pluginsdk.Resource{Schema: map[string]*pluginsdk.Schema{
						"name": {
							Type:         pluginsdk.TypeString,
							Required:     true,
							ValidateFunc: validation.StringIsNotEmpty,
						},
						"auth_client_namespace": {
							Type:         pluginsdk.TypeString,
							Required:     true,
							ValidateFunc: validation.StringIsNotEmpty,
						},
					}},
				},
			}},
		},
	}
}

func (r Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{}
}
