// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package vmware_netapp_volume_attachment

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/vmware/2022-05-01/datastores"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	vmwareclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/vmware/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := vmwareclient.From(metadata.Client).DataStoreClient
			id, err := datastores.ParseDataStoreID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			resp, err := client.Get(ctx, *id)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return metadata.MarkAsGone(id)
				}
				return fmt.Errorf("retrieving %s: %+v", *id, err)
			}

			return r.flatten(metadata, id, resp.Model)
		},
		Timeout: 5 * time.Minute,
	}
}

func (r Resource) flatten(metadata sdk.ResourceMetaData, id *datastores.DataStoreId, model *datastores.Datastore) error {
	clusterId := datastores.NewClusterID(id.SubscriptionId, id.ResourceGroupName, id.PrivateCloudName, id.ClusterName)

	state := NetappFileVolumeAttachment{
		Name:            id.DataStoreName,
		VmwareClusterId: clusterId.ID(),
	}

	if model != nil {
		if props := model.Properties; props != nil {
			if props.NetAppVolume != nil {
				state.NetAppVolumeId = props.NetAppVolume.Id
			}
		}
	}

	if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, id); err != nil {
		return err
	}

	return metadata.Encode(&state)
}

type NetappFileVolumeAttachment struct {
	Name            string `tfschema:"name"`
	NetAppVolumeId  string `tfschema:"netapp_volume_id"`
	VmwareClusterId string `tfschema:"vmware_cluster_id"`
}
