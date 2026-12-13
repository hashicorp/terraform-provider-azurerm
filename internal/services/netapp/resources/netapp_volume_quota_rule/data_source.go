// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package netapp_volume_quota_rule

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/netapp/2026-05-01/volumequotarules"
	"github.com/hashicorp/go-azure-sdk/resource-manager/netapp/2026-05-01/volumes"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	netappclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/netapp/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/netapp/models"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

type DataSource struct{}

var _ sdk.DataSource = DataSource{}

func (r DataSource) ResourceType() string {
	return "azurerm_netapp_volume_quota_rule"
}

func (r DataSource) Description() string {
	return "Use this data source to access information about an existing Volume Quota Rule."
}

func (r DataSource) ModelObject() any {
	return &models.NetAppVolumeQuotaRuleDataSourceModel{}
}

func (r DataSource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return volumequotarules.ValidateVolumeQuotaRuleID
}

func (r DataSource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Description: "The name of this Volume Quota Rule.",
			Type:        pluginsdk.TypeString,
			Required:    true,
		},

		"volume_id": {
			Description:  "The NetApp volume ID where the Volume Quota Rule is assigned to.",
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: volumequotarules.ValidateVolumeID,
		},
	}
}

func (r DataSource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"location": commonschema.LocationComputed(),

		"quota_target": {
			Description: "The quota Target.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},

		"quota_size_in_kib": {
			Description: "The quota size in kibibytes.",
			Type:        pluginsdk.TypeInt,
			Computed:    true,
		},

		"quota_type": {
			Description: "The quota type.",
			Type:        pluginsdk.TypeString,
			Computed:    true,
		},
	}
}

func (r DataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := netappclient.From(metadata.Client).VolumeQuotaRules

			var state models.NetAppVolumeQuotaRuleDataSourceModel
			if err := metadata.Decode(&state); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			volumeID, err := volumes.ParseVolumeID(state.VolumeID)
			if err != nil {
				return err
			}

			id := volumequotarules.NewVolumeQuotaRuleID(account.From(metadata.Client).SubscriptionId, volumeID.ResourceGroupName, volumeID.NetAppAccountName, volumeID.CapacityPoolName, volumeID.VolumeName, state.Name)

			resp, err := client.Get(ctx, id)
			if err != nil {
				if resp.HttpResponse.StatusCode == http.StatusNotFound {
					return fmt.Errorf("%s was not found", id)
				}
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			model := resp.Model
			if model == nil || model.Properties == nil {
				return fmt.Errorf("retrieving %s: model was nil", id)
			}

			state.Location = location.Normalize(model.Location)
			state.QuotaSizeInKiB = pointer.From(model.Properties.QuotaSizeInKiBs)
			state.QuotaTarget = pointer.From(model.Properties.QuotaTarget)
			state.QuotaType = pointer.FromEnum(model.Properties.QuotaType)

			metadata.SetID(id)

			return metadata.Encode(&state)
		},
	}
}
