// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package app_service_certificate_order

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/certificateregistration/2023-12-01/appservicecertificateorders"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	webclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/web/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing App Service Certificate Order.",
		Read:        dataSourceAppServiceCertificateOrderRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description: "The name of the App Service.",
					Type:        pluginsdk.TypeString,
					Required:    true,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"auto_renew": {
					Description: "True if the certificate should be automatically renewed when it expires; otherwise, false.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"certificates": {
					Description: "State of the Key Vault Secret.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"certificate_name": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},

							"key_vault_id": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},

							"key_vault_secret_name": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},

							"provisioning_state": {
								Type:     pluginsdk.TypeString,
								Computed: true,
							},
						},
					},
				},

				"csr": {
					Description: "Last CSR that was created for this order.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"distinguished_name": {
					Description: "The Distinguished Name for the App Service Certificate Order.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"key_size": {
					Description: "Certificate key size.",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"product_type": {
					Description: "Certificate product type, such as `Standard` or `WildCard`.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"validity_in_years": {
					Description: "Duration in years (must be between 1 and 3).",
					Type:        pluginsdk.TypeInt,
					Computed:    true,
				},

				"domain_verification_token": {
					Description: "Domain verification token.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"status": {
					Description: "Current order status.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"expiration_time": {
					Description: "Certificate expiration time.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"is_private_key_external": {
					Description: "Whether the private key is external.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"app_service_certificate_not_renewable_reasons": {
					Description: "Reasons why App Service Certificate is not renewable at the current moment.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"signed_certificate_thumbprint": {
					Description: "Certificate thumbprint for signed certificate.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"root_thumbprint": {
					Description: "Certificate thumbprint for root certificate.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"intermediate_thumbprint": {
					Description: "Certificate thumbprint intermediate certificate.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"tags": commonschema.TagsDataSource(),
			}
		}),
	}
}

func dataSourceAppServiceCertificateOrderRead(d *pluginsdk.ResourceData, meta any) error {
	client := webclient.From(meta).AppServiceCertificateOrdersClient

	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := appservicecertificateorders.NewCertificateOrderID(account.From(meta).SubscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.CertificateOrderName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.Normalize(model.Location))
		d.Set("tags", model.Tags)

		if props := model.Properties; props != nil {
			d.Set("auto_renew", props.AutoRenew)
			d.Set("csr", props.Csr)
			d.Set("distinguished_name", props.DistinguishedName)
			d.Set("key_size", props.KeySize)
			d.Set("validity_in_years", props.ValidityInYears)
			d.Set("domain_verification_token", props.DomainVerificationToken)
			d.Set("status", pointer.FromEnum(props.Status))
			d.Set("is_private_key_external", props.IsPrivateKeyExternal)
			d.Set("certificates", flattenArmCertificateOrderCertificate(props.Certificates))
			d.Set("app_service_certificate_not_renewable_reasons", flattenAppServiceCertificateNotRenewableReasons(props.AppServiceCertificateNotRenewableReasons))
			d.Set("expiration_time", props.ExpirationTime)
			d.Set("product_type", flattenProductType(props.ProductType))

			if signedCertificate := props.SignedCertificate; signedCertificate != nil {
				d.Set("signed_certificate_thumbprint", signedCertificate.Thumbprint)
			}

			if root := props.Root; root != nil {
				d.Set("root_thumbprint", root.Thumbprint)
			}

			if intermediate := props.Intermediate; intermediate != nil {
				d.Set("intermediate_thumbprint", intermediate.Thumbprint)
			}
		}
	}

	return nil
}
