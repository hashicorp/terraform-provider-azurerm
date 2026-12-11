// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package app_service_certificate

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/web/2023-12-01/certificates"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	webclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/web/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an App Service Certificate.",
		Read:        dataSourceAppServiceCertificateRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the certificate.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"friendly_name": {
					Description: "The friendly name of the certificate.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"subject_name": {
					Description: "The subject name of the certificate.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"host_names": {
					Description: "List of host names the certificate applies to.",
					Type:        pluginsdk.TypeList,
					Computed:    true,
					Elem: &pluginsdk.Schema{
						Type: pluginsdk.TypeString,
					},
				},

				"issuer": {
					Description: "The name of the certificate issuer.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"issue_date": {
					Description: "The issue date for the certificate.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"expiration_date": {
					Description: "The expiration date for the certificate.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"thumbprint": {
					Description: "The thumbprint for the certificate.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"tags": commonschema.Tags(),
			}
		}),
	}
}

func dataSourceAppServiceCertificateRead(d *pluginsdk.ResourceData, meta any) error {
	client := webclient.From(meta).CertificatesClient

	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := certificates.NewCertificateID(account.From(meta).SubscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}

		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.CertificateName)
	d.Set("resource_group_name", id.ResourceGroupName)

	if model := resp.Model; model != nil {
		d.Set("location", location.Normalize(model.Location))
		d.Set("tags", model.Tags)

		if props := model.Properties; props != nil {
			d.Set("friendly_name", props.FriendlyName)
			d.Set("subject_name", props.SubjectName)
			d.Set("host_names", props.HostNames)
			d.Set("issuer", props.Issuer)
			d.Set("issue_date", props.IssueDate)
			d.Set("expiration_date", props.ExpirationDate)
			d.Set("thumbprint", props.Thumbprint)
		}
	}

	return nil
}
