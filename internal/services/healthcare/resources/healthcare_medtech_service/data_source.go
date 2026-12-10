// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package healthcare_medtech_service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/identity"
	"github.com/hashicorp/go-azure-sdk/resource-manager/healthcareapis/2022-12-01/iotconnectors"
	"github.com/hashicorp/go-azure-sdk/resource-manager/healthcareapis/2024-03-31/workspaces"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	healthcareclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/healthcare/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/healthcare/validate"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/timeouts"
)

func RegisterDataSource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Description: "Use this data source to access information about an existing Healthcare Med Tech Service.",
		Read:        dataSourceHealthcareIotConnectorRead,

		Timeouts: &pluginsdk.ResourceTimeout{
			Read: pluginsdk.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: pluginsdk.SchemaOnFirstUse(func() map[string]*pluginsdk.Schema {
			return map[string]*pluginsdk.Schema{
				"name": {
					Description:  "The name of the Healthcare Med Tech Service.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: validate.MedTechServiceName(),
				},

				"workspace_id": {
					Description:  "The ID of the Healthcare Workspace in which the Healthcare Med Tech Service exists.",
					Type:         pluginsdk.TypeString,
					Required:     true,
					ValidateFunc: workspaces.ValidateWorkspaceID,
				},

				"identity": commonschema.SystemOrUserAssignedIdentityComputed(),

				"eventhub_namespace_name": {
					Description: "The namespace name of the Event Hub of the Healthcare Med Tech Service.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"eventhub_name": {
					Description: "The name of the Event Hub of the Healthcare Med Tech Service.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"eventhub_consumer_group_name": {
					Description: "The Consumer Group of the Event Hub of the Healthcare Med Tech Service.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},

				"device_mapping_json": {
					Description: "The Device Mappings of the Med Tech Service.",
					Type:        pluginsdk.TypeString,
					Computed:    true,
				},
			}
		}),
	}
}

func dataSourceHealthcareIotConnectorRead(d *pluginsdk.ResourceData, meta any) error {
	client := healthcareclient.From(meta).HealthcareWorkspaceIotConnectorsClient
	subscriptionId := account.From(meta).SubscriptionId
	domainSuffix, ok := account.From(meta).Environment.ServiceBus.DomainSuffix()
	if !ok {
		return errors.New("unable to retrieve the Domain Suffix for ServiceBus, this is not configured for this Cloud Environment")
	}

	ctx, cancel := timeouts.ForRead(meta, d)
	defer cancel()

	workspaceId, err := workspaces.ParseWorkspaceID(d.Get("workspace_id").(string))
	if err != nil {
		return err
	}

	id := iotconnectors.NewIotConnectorID(subscriptionId, workspaceId.ResourceGroupName, workspaceId.WorkspaceName, d.Get("name").(string))

	resp, err := client.Get(ctx, id)
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return fmt.Errorf("%s was not found", id)
		}
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	d.SetId(id.ID())
	d.Set("name", id.IotConnectorName)

	d.Set("workspace_id", workspaceId.ID())

	if m := resp.Model; m != nil {
		i, err := identity.FlattenLegacySystemAndUserAssignedMap(m.Identity)
		if err != nil {
			return fmt.Errorf("flattening `identity`: %+v", err)
		}
		if err := d.Set("identity", i); err != nil {
			return fmt.Errorf("setting `identity`: %+v", err)
		}

		if props := m.Properties; props != nil {
			eventHubNamespaceName := ""
			if config := props.IngestionEndpointConfiguration; config != nil {
				d.Set("eventhub_consumer_group_name", pointer.From(config.ConsumerGroup))
				d.Set("eventhub_name", pointer.From(config.EventHubName))

				if props.IngestionEndpointConfiguration.FullyQualifiedEventHubNamespace != nil {
					suffixToTrim := "." + *domainSuffix
					eventHubNamespaceName = strings.TrimSuffix(*props.IngestionEndpointConfiguration.FullyQualifiedEventHubNamespace, suffixToTrim)
				}
			}

			d.Set("eventhub_namespace_name", eventHubNamespaceName)

			mapContent := ""
			if props.DeviceMapping != nil {
				deviceMapData, err := json.Marshal(props.DeviceMapping)
				if err != nil {
					return err
				}

				var m map[string]*json.RawMessage
				if err = json.Unmarshal(deviceMapData, &m); err != nil {
					return err
				}
				if v, ok := m["content"]; ok {
					contents, err := json.Marshal(v)
					if err != nil {
						return err
					}
					mapContent = string(contents)
				}
			}
			d.Set("device_mapping_json", mapContent)
		}
	}
	return nil
}
