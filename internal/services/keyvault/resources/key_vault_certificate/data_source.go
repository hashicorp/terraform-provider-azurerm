// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package key_vault_certificate

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/keyvault"
	keyvaultclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/keyvault/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/keyvault/parse"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tags"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
	kv "github.com/jackofallops/kermit/sdk/keyvault/7.4/keyvault"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Key Vault Certificate.",
		Read:        dataSourceKeyVaultCertificateRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			// TODO: Change this back to 5min, once https://github.com/hashicorp/terraform-provider-azurerm/issues/11059 is addressed.
			Read: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Key Vault Certificate.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: keyvault.ValidateNestedItemName,
				},

				"key_vault_id": commonschema.ResourceIDReferenceRequired(&commonids.KeyVaultId{}, "Key Vault"),

				"resource_manager_id": {
					Description: "The (Versioned) ID for this Key Vault Certificate. This property points to a specific version of a Key Vault Certificate, as such using this won't auto-rotate values if used in other Azure Services.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"resource_manager_versionless_id": {
					Description: "The Versionless ID of the Key Vault Certificate. This property allows other Azure Services (that support it) to auto-rotate their value when the Key Vault Certificate is updated.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"version": {
					Description: "The version of the certificate to look up.",
					Type:        pluginsdk.TypeString,
					Optional:    true,
					// Note: O+C because Azure returns a version in the ID, which is set into state
					Computed: true,
				},

				// Computed
				"certificate_policy": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"issuer_parameters": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"name": {
											Description: "The name of the Certificate Issuer.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
									},
								},
							},
							"key_properties": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"curve": {
											Type:     pluginsdk.TypeString,
											Computed: true,
										},
										"exportable": {
											Description: "Whether this Certificate is exportable.",
											Type:        pluginsdk.TypeBool,
											Computed:    true,
										},
										"key_size": {
											Description: "The size of the Key used in the Certificate.",
											Type:        pluginsdk.TypeInt,
											Computed:    true,
										},
										"key_type": {
											Description: "The Type of Key, for example `RSA`.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
										"reuse_key": {
											Description: "Whether the key is reusable.",
											Type:        pluginsdk.TypeBool,
											Computed:    true,
										},
									},
								},
							},

							"lifetime_action": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"action": {
											Type:     pluginsdk.TypeList,
											Computed: true,
											Elem: &pluginsdk.Resource{
												Schema: map[string]*pluginsdk.Schema{
													"action_type": {
														Description: "The Type of action to be performed when the lifetime trigger is triggered.",
														Type:        pluginsdk.TypeString,
														Computed:    true,
													},
												},
											},
										},
										"trigger": {
											Type:     pluginsdk.TypeList,
											Computed: true,
											Elem: &pluginsdk.Resource{
												Schema: map[string]*pluginsdk.Schema{
													"days_before_expiry": {
														Description: "The number of days before the Certificate expires that the action associated with this Trigger should run.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
													"lifetime_percentage": {
														Description: "The percentage at which during the Certificates Lifetime the action associated with this Trigger should run.",
														Type:        pluginsdk.TypeInt,
														Computed:    true,
													},
												},
											},
										},
									},
								},
							},

							"secret_properties": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"content_type": {
											Description: "The Content-Type of the Certificate, for example `application/x-pkcs12` for a PFX or `application/x-pem-file` for a PEM.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
									},
								},
							},

							"x509_certificate_properties": {
								Type:     pluginsdk.TypeList,
								Computed: true,
								Elem: &pluginsdk.Resource{
									Schema: map[string]*pluginsdk.Schema{
										"extended_key_usage": {
											Description: "A list of Extended/Enhanced Key Usages.",
											Type:        pluginsdk.TypeList,
											Computed:    true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeString,
											},
										},
										"key_usage": {
											Description: "A list of uses associated with this Key.",
											Type:        pluginsdk.TypeList,
											Computed:    true,
											Elem: &pluginsdk.Schema{
												Type: pluginsdk.TypeString,
											},
										},
										"subject": {
											Description: "The Certificate's Subject.",
											Type:        pluginsdk.TypeString,
											Computed:    true,
										},
										"subject_alternative_names": {
											Type:     pluginsdk.TypeList,
											Computed: true,
											Elem: &pluginsdk.Resource{
												Schema: map[string]*pluginsdk.Schema{
													"emails": {
														Description: "A list of email addresses identified by this Certificate.",
														Type:        pluginsdk.TypeList,
														Computed:    true,
														Elem: &pluginsdk.Schema{
															Type: pluginsdk.TypeString,
														},
													},
													"dns_names": {
														Description: "A list of alternative DNS names (FQDNs) identified by the Certificate.",
														Type:        pluginsdk.TypeList,
														Computed:    true,
														Elem: &pluginsdk.Schema{
															Type: pluginsdk.TypeString,
														},
													},
													"upns": {
														Description: "A list of User Principal Names identified by the Certificate.",
														Type:        pluginsdk.TypeList,
														Computed:    true,
														Elem: &pluginsdk.Schema{
															Type: pluginsdk.TypeString,
														},
													},
												},
											},
										},
										"validity_in_months": {
											Description: "The Certificates Validity Period in Months.",
											Type:        pluginsdk.TypeInt,
											Computed:    true,
										},
									},
								},
							},
						},
					},
				},

				"secret_id": {
					Description: "The ID of the associated Key Vault Secret.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"versionless_id": {
					Description: "The Base ID of the Key Vault Certificate.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"versionless_secret_id": {
					Description: "The Base ID of the Key Vault Secret.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"certificate_data": {
					Description: "The raw Key Vault Certificate data represented as a hexadecimal string.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"certificate_data_base64": {
					Description: "The raw Key Vault Certificate data represented as a base64 string.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"thumbprint": {
					Description: "The X509 Thumbprint of the Key Vault Certificate represented as a hexadecimal string.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"expires": {
					Description: "Expiry date of certificate in RFC3339 format.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"not_before": {
					Description: "Not Before date of certificate in RFC3339 format.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceKeyVaultCertificateRead(d *pluginsdk.ResourceData, meta any) error {
	keyVaultsClient := keyvaultclient.From(meta)
	client := keyvaultclient.From(meta).ManagementClient
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	name := d.Get("name").(string)
	keyVaultId, err := commonids.ParseKeyVaultID(d.Get("key_vault_id").(string))
	if err != nil {
		return err
	}
	version := d.Get("version").(string)

	keyVaultBaseUri, err := keyVaultsClient.BaseUriForKeyVault(ctx, *keyVaultId)
	if err != nil {
		return fmt.Errorf("looking up base uri for Key %q in %s: %+v", name, *keyVaultId, err)
	}

	cert, err := client.GetCertificate(ctx, *keyVaultBaseUri, name, version)
	if err != nil {
		if response.WasNotFound(cert.Response.Response) {
			return fmt.Errorf("a Certificate named %q was not found in Key Vault at URI %q", name, *keyVaultBaseUri)
		}

		return fmt.Errorf("reading Key Vault Certificate: %+v", err)
	}

	if cert.ID == nil || *cert.ID == "" {
		return fmt.Errorf("failure reading Key Vault Certificate ID for %q", name)
	}

	id, err := keyvault.ParseNestedItemID(*cert.ID, keyvault.VersionTypeVersioned, keyvault.NestedItemTypeCertificate)
	if err != nil {
		return err
	}
	d.SetId(id.ID())

	d.Set("name", id.Name)

	if err := d.Set("certificate_policy", flattenKeyVaultCertificatePolicyForDataSource(cert.Policy)); err != nil {
		return fmt.Errorf("setting Key Vault Certificate Policy: %+v", err)
	}

	d.Set("version", id.Version)
	d.Set("secret_id", cert.Sid)
	d.Set("versionless_id", id.VersionlessID())

	d.Set("resource_manager_id", parse.NewCertificateID(keyVaultId.SubscriptionId, keyVaultId.ResourceGroupName, keyVaultId.VaultName, id.Name, id.Version).ID())
	d.Set("resource_manager_versionless_id", parse.NewCertificateVersionlessID(keyVaultId.SubscriptionId, keyVaultId.ResourceGroupName, keyVaultId.VaultName, id.Name).ID())

	if cert.Sid != nil {
		secretId, err := keyvault.ParseNestedItemID(*cert.Sid, keyvault.VersionTypeVersioned, keyvault.NestedItemTypeSecret)
		if err != nil {
			return err
		}
		d.Set("versionless_secret_id", secretId.VersionlessID())
	}

	certificateData := ""
	if contents := cert.Cer; contents != nil {
		certificateData = strings.ToUpper(hex.EncodeToString(*contents))
	}
	d.Set("certificate_data", certificateData)

	certificateDataBase64 := ""
	if contents := cert.Cer; contents != nil {
		certificateDataBase64 = base64.StdEncoding.EncodeToString(*contents)
	}
	d.Set("certificate_data_base64", certificateDataBase64)

	thumbprint := ""
	if v := cert.X509Thumbprint; v != nil {
		x509Thumbprint, err := base64.RawURLEncoding.DecodeString(*v)
		if err != nil {
			return err
		}

		thumbprint = strings.ToUpper(hex.EncodeToString(x509Thumbprint))
	}
	d.Set("thumbprint", thumbprint)

	expireString, err := cert.Attributes.Expires.MarshalText()
	if err != nil {
		return fmt.Errorf("parsing expiry time of certificate: %+v", err)
	}

	e, err := time.Parse(time.RFC3339, string(expireString))
	if err != nil {
		return fmt.Errorf("converting text to Time struct: %+v", err)
	}

	d.Set("expires", e.Format(time.RFC3339))

	notBeforeString, err := cert.Attributes.NotBefore.MarshalText()
	if err != nil {
		return fmt.Errorf("parsing not-before time of certificate: %+v", err)
	}

	n, err := time.Parse(time.RFC3339, string(notBeforeString))
	if err != nil {
		return fmt.Errorf("converting text to Time struct: %+v", err)
	}

	d.Set("not_before", n.Format(time.RFC3339))

	return tags.FlattenAndSet(d, cert.Tags)
}

func flattenKeyVaultCertificatePolicyForDataSource(input *kv.CertificatePolicy) []any {
	if input == nil {
		return []any{}
	}

	policy := make(map[string]any)

	if params := input.IssuerParameters; params != nil {
		policy["issuer_parameters"] = []any{
			map[string]any{
				"name": pointer.From(params.Name),
			},
		}
	}

	// key properties
	if props := input.KeyProperties; props != nil {
		var curve, keyType string
		var exportable, reuseKey bool
		var keySize int
		curve = string(props.Curve)
		if props.Exportable != nil {
			exportable = *props.Exportable
		}
		if props.ReuseKey != nil {
			reuseKey = *props.ReuseKey
		}
		if props.KeySize != nil {
			keySize = int(*props.KeySize)
		}
		if props.KeyType != "" {
			keyType = string(props.KeyType)
		}

		policy["key_properties"] = []any{
			map[string]any{
				"curve":      curve,
				"exportable": exportable,
				"key_size":   keySize,
				"key_type":   keyType,
				"reuse_key":  reuseKey,
			},
		}
	}

	// lifetime actions
	lifetimeActions := make([]any, 0)
	if actions := input.LifetimeActions; actions != nil {
		for _, action := range *actions {
			lifetimeAction := make(map[string]any)

			actionOutput := make(map[string]any)
			if act := action.Action; act != nil {
				actionOutput["action_type"] = string(act.ActionType)
			}
			lifetimeAction["action"] = []any{actionOutput}

			triggerOutput := make(map[string]any)
			if trigger := action.Trigger; trigger != nil {
				if days := trigger.DaysBeforeExpiry; days != nil {
					triggerOutput["days_before_expiry"] = int(*trigger.DaysBeforeExpiry)
				}

				if days := trigger.LifetimePercentage; days != nil {
					triggerOutput["lifetime_percentage"] = int(*trigger.LifetimePercentage)
				}
			}
			lifetimeAction["trigger"] = []any{triggerOutput}
			lifetimeActions = append(lifetimeActions, lifetimeAction)
		}
	}
	policy["lifetime_action"] = lifetimeActions

	// secret properties
	if props := input.SecretProperties; props != nil {
		policy["secret_properties"] = []any{
			map[string]any{
				"content_type": pointer.From(props.ContentType),
			},
		}
	}

	// x509 Certificate Properties
	if props := input.X509CertificateProperties; props != nil {
		var subject string
		var validityInMonths int
		if props.Subject != nil {
			subject = *props.Subject
		}
		if props.ValidityInMonths != nil {
			validityInMonths = int(*props.ValidityInMonths)
		}

		usages := make([]string, 0)
		if props.KeyUsage != nil {
			for _, usage := range *props.KeyUsage {
				usages = append(usages, string(usage))
			}
		}

		sanOutputs := make([]any, 0)
		if san := props.SubjectAlternativeNames; san != nil {
			sanOutputs = append(sanOutputs, map[string]any{
				"emails":    pluginsdk.FlattenSlice(san.Emails),
				"dns_names": pluginsdk.FlattenSlice(san.DNSNames),
				"upns":      pluginsdk.FlattenSlice(san.Upns),
			})
		}

		policy["x509_certificate_properties"] = []any{
			map[string]any{
				"key_usage":                 usages,
				"subject":                   subject,
				"validity_in_months":        validityInMonths,
				"extended_key_usage":        pluginsdk.FlattenSlice(props.Ekus),
				"subject_alternative_names": sanOutputs,
			},
		}
	}

	return []any{policy}
}
