// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package iothub_dps

import (
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	iothubclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/iothub/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/iothub/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing IotHub Device Provisioning Service.",
		Read:        dataSourceIotHubDPSRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Iot Device Provisioning Service resource.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.IoTHubName,
				},

				"resource_group_name": commonschema.ResourceGroupNameForDataSource(),

				"location": commonschema.LocationComputed(),

				"allocation_policy": {
					Description: "The allocation policy of the IoT Device Provisioning Service.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"device_provisioning_host_name": {
					Description: "The device endpoint of the IoT Device Provisioning Service.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"id_scope": {
					Description: "The unique identifier of the IoT Device Provisioning Service.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"service_operations_host_name": {
					Description: "The service endpoint of the IoT Device Provisioning Service.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"tags": commonschema.Tags(),
			}
		}),
	}
}

func dataSourceIotHubDPSRead(d *pluginsdk.ResourceData, meta any) error {
	client := iothubclient.From(meta).DPSResourceClient
	subscriptionId := account.From(meta).SubscriptionId
	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	id := commonids.NewProvisioningServiceID(subscriptionId, d.Get("resource_group_name").(string), d.Get("name").(string))

	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("the IoT Device Provisioning Service %s was not found", id)
		}

		return fmt.Errorf("retrieving IoT Device Provisioning Service %s: %+v", id, err)
	}

	d.Set("name", id.ProvisioningServiceName)
	d.Set("resource_group_name", id.ResourceGroupName)
	d.SetId(id.ID())

	if model := resp.Model; model != nil {
		d.Set("location", location.Normalize(model.Location))

		props := model.Properties
		d.Set("service_operations_host_name", props.ServiceOperationsHostName)
		d.Set("device_provisioning_host_name", props.DeviceProvisioningHostName)
		d.Set("id_scope", props.IdScope)
		d.Set("allocation_policy", pointer.FromEnum(props.AllocationPolicy))
		d.Set("tags", flattenTags(model.Tags))
	}

	return nil
}
