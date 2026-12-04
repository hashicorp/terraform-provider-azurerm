// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package api_management_backend

import (
	"fmt"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/apimanagement/2024-05-01/backend"
	"github.com/hashicorp/terraform-provider-azurerm/helpers/tf"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	apimanagementclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/apimanagement/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func resourceApiManagementBackendCreateUpdate(d *pluginsdk.ResourceData, meta any) error {
	client := apimanagementclient.From(meta).BackendClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForCreateUpdate(meta, d)
	defer cancel()

	id := backend.NewBackendID(subscriptionId, d.Get("resource_group_name").(string), d.Get("api_management_name").(string), d.Get("name").(string))

	if d.IsNewResource() {
		if !features.From(meta).SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
			existing, err := client.Get(ctx, id)
			if err != nil {
				if !response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("checking for presence of existing %s: %+v", id, err)
				}
			}

			if !response.WasNotFound(existing.HttpResponse) {
				return tf.ImportAsExistsError("azurerm_api_management_backend", id.ID())
			}
		}
	}

	properties := new(backend.BackendContractProperties)

	// Pool type backends are very particular about what fields can and cannot be set
	if poolRaw, ok := d.GetOk("pool"); ok {
		properties.Type = pointer.To(backend.BackendTypePool)
		properties.Pool = expandApiManagementBackendPool(poolRaw.([]any))
	} else {
		properties.Type = pointer.To(backend.BackendTypeSingle) // Set the type to Single if pool is not defined
		credentialsRaw := d.Get("credentials").([]any)
		properties.Credentials = expandApiManagementBackendCredentials(credentialsRaw)
		properties.Protocol = pointer.ToEnum[backend.BackendProtocol](d.Get("protocol").(string))
		proxyRaw := d.Get("proxy").([]any)
		properties.Proxy = expandApiManagementBackendProxy(proxyRaw)
		tlsRaw := d.Get("tls").([]any)
		properties.Tls = expandApiManagementBackendTls(tlsRaw)
		properties.Url = pointer.To(d.Get("url").(string))

		if v, ok := d.GetOk("circuit_breaker_rule"); ok {
			properties.CircuitBreaker = expandApiManagementBackendCircuitBreaker(v.([]any))
		}
		if serviceFabricClusterRaw, ok := d.GetOk("service_fabric_cluster"); ok {
			serviceFabricCluster, err := expandApiManagementBackendServiceFabricCluster(serviceFabricClusterRaw.([]any))
			if err != nil {
				return err
			}
			properties.Properties = &backend.BackendProperties{
				ServiceFabricCluster: serviceFabricCluster,
			}
		}
		if resourceID, ok := d.GetOk("resource_id"); ok {
			properties.ResourceId = pointer.To(resourceID.(string))
		}
	}

	backendContract := backend.BackendContract{
		Properties: properties,
	}

	if description, ok := d.GetOk("description"); ok {
		backendContract.Properties.Description = pointer.To(description.(string))
	}
	if title, ok := d.GetOk("title"); ok {
		backendContract.Properties.Title = pointer.To(title.(string))
	}

	if _, err := client.CreateOrUpdate(ctx, id, backendContract, backend.CreateOrUpdateOperationOptions{}); err != nil {
		return fmt.Errorf("creating/updating %s: %+v", id, err)
	}

	d.SetId(id.ID())
	return resourceApiManagementBackendRead(d, meta)
}
