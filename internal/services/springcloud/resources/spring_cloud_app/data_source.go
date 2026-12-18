// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package spring_cloud_app

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/appplatform/2024-01-01-preview/appplatform"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	springcloudclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/springcloud/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/springcloud/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description:        "Use this data source to access information about an existing Spring Cloud Application.",
		DeprecationMessage: "Azure Spring Apps is now deprecated and will be retired on 2028-05-31 - as such the `azurerm_spring_cloud_app` data source is deprecated and will be removed in a future major version of the AzureRM Provider. See https://aka.ms/asaretirement for more information.",

		Read: dataSourceSpringCloudAppRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Spring Cloud Application.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.SpringCloudAppName,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"service_name": {
					Description:  "The name of the Spring Cloud Service.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.SpringCloudServiceName,
				},

				"fqdn": {
					Description: "The Fully Qualified DNS Name.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"https_only": {
					Description: "Whether only HTTPS is allowed.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"identity": commonschema.SystemAssignedUserAssignedIdentityComputed(),

				"is_public": {
					Description: "Whether the Spring Cloud Application has a public endpoint.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"persistent_disk": {
					Type:     pluginsdk.TypeList,
					Computed: true,
					Elem: &pluginsdk.Resource{
						Schema: map[string]*pluginsdk.Schema{
							"mount_path": {
								Description: "The mount path of the persistent disk.",
								Type:        pluginsdk.TypeString,
								Computed:    true,
							},

							"size_in_gb": {
								Description: "The size of the persistent disk in GB.",
								Type:        pluginsdk.TypeInt,
								Computed:    true,
							},
						},
					},
				},

				"tls_enabled": {
					Description: "Whether End to End TLS is Enabled.",
					Type:        pluginsdk.TypeBool,
					Computed:    true,
				},

				"url": {
					Description: "The public endpoint of the Spring Cloud Application.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
			}
		}),
	}
}

func dataSourceSpringCloudAppRead(d *pluginsdk.ResourceData, meta any) error {
	client := springcloudclient.From(meta).AppsClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := appplatform.NewAppID(subscriptionId, d.Get("resource_group_name").(string), d.Get("service_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id.ResourceGroupName, id.SpringName, id.AppName, "")
	if err != nil {
		if response.WasNotFound(resp.Response.Response) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())

	d.Set("name", id.AppName)
	d.Set("service_name", id.SpringName)
	d.Set("resource_group_name", id.ResourceGroupName)
	identity, err := flattenSpringCloudAppIdentity(resp.Identity)
	if err != nil {
		return fmt.Errorf("flattening `identity`: %+v", err)
	}
	if err := d.Set("identity", identity); err != nil {
		return fmt.Errorf("setting `identity`: %+v", err)
	}

	if prop := resp.Properties; prop != nil {
		d.Set("fqdn", prop.Fqdn)
		d.Set("https_only", prop.HTTPSOnly)
		d.Set("is_public", prop.Public)
		d.Set("url", prop.URL)
		d.Set("tls_enabled", prop.EnableEndToEndTLS)

		if err := d.Set("persistent_disk", flattenSpringCloudAppPersistentDisk(prop.PersistentDisk)); err != nil {
			return fmt.Errorf("setting `persistent_disk`: %+v", err)
		}
	}

	return nil
}
