// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package horizondb_cluster

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/resource-manager/horizondb/2026-10-01-preview/clusters"
	"github.com/hashicorp/go-azure-sdk/resource-manager/horizondb/2026-10-01-preview/passwordauthentications"
	"github.com/hashicorp/go-azure-sdk/resource-manager/horizondb/2026-10-01-preview/pools"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	horizondbclient "github.com/hashicorp/terraform-provider-azurerm/internal/services/horizondb/client"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 5 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			id, err := clusters.ParseClusterIDInsensitively(metadata.ResourceData.Id())
			if err != nil {
				return err
			}
			resp, err := horizondbclient.From(metadata.Client).ClustersClient.Get(ctx, *id)
			if err != nil {
				if response.WasNotFound(resp.HttpResponse) {
					return metadata.MarkAsGone(*id)
				}
				return fmt.Errorf("retrieving %s: %+v", id, err)
			}

			pool, err := readHorizondbClusterPool(ctx, metadata, *id, resp.Model)
			if err != nil {
				return err
			}

			login, err := readHorizondbClusterAdministratorLogin(ctx, horizondbclient.From(metadata.Client).PasswordAuthenticationsClient, *id)
			if err != nil {
				return err
			}

			return r.flatten(metadata, id, resp.Model, pool, login)
		},
	}
}

type HorizondbClusterPointInTimeRestore struct {
	SourceHorizondbClusterId string `tfschema:"source_horizondb_cluster_id"`
	PointInTimeUtc           string `tfschema:"point_in_time_utc"`
	SourceLocation           string `tfschema:"source_location"`
}

type HorizondbClusterPool struct {
	Name                 string                        `tfschema:"name"`
	Id                   string                        `tfschema:"id"`
	Compute              []HorizondbClusterPoolCompute `tfschema:"compute"`
	NodeCount            int64                         `tfschema:"node_count"`
	HighAvailabilityMode string                        `tfschema:"high_availability_mode"`
}

type HorizondbClusterPoolCompute struct {
	Processor  string `tfschema:"processor"`
	Generation int64  `tfschema:"generation"`
	VCores     int64  `tfschema:"vcores"`
}

func (Resource) Description() string {
	return "Manages a HorizonDB Cluster."
}

func validateHorizondbClusterPoolConfig(config cty.Value) error {
	if !config.IsKnown() || config.IsNull() {
		return nil
	}

	block := config.GetAttr("read_write_pool")
	if !block.IsKnown() || block.IsNull() || block.LengthInt() == 0 {
		return nil
	}

	pool := block.AsValueSlice()[0]
	if !pool.IsKnown() || pool.IsNull() {
		return nil
	}

	name, clusterName := pool.GetAttr("name"), config.GetAttr("name")
	if name.IsKnown() && !name.IsNull() && clusterName.IsKnown() && !clusterName.IsNull() && strings.EqualFold(name.AsString(), clusterName.AsString()) {
		return errors.New("`read_write_pool.name` must differ from the cluster `name`")
	}

	count, mode := pool.GetAttr("node_count"), pool.GetAttr("high_availability_mode")
	if count.IsKnown() && !count.IsNull() && mode.IsKnown() && !mode.IsNull() {
		nodes, _ := count.AsBigFloat().Int64()

		if nodes == 1 && mode.AsString() != string(pools.PoolHighAvailabilityModeDisabled) {
			return errors.New("`read_write_pool.high_availability_mode` must be `Disabled` for one node")
		}

		if nodes > 1 && mode.AsString() == string(pools.PoolHighAvailabilityModeDisabled) {
			return errors.New("`read_write_pool.high_availability_mode` must not be `Disabled` for two or more nodes")
		}
	}

	return nil
}

func createHorizondbClusterPool(ctx context.Context, metadata sdk.ResourceMetaData, clusterId clusters.ClusterId, state HorizondbClusterPool) error {
	id := pools.NewPoolID(clusterId.SubscriptionId, clusterId.ResourceGroupName, clusterId.ClusterName, state.Name)
	compute := state.Compute[0]
	payload := pools.Pool{
		Properties: &pools.PoolProperties{
			ComputeModel: pools.PoolComputeModel{
				Type:              pools.PoolComputeModelTypeProvisioned,
				ComputeProcessor:  pools.ComputeProcessorType(compute.Processor),
				ComputeGeneration: compute.Generation,
				VCores:            compute.VCores,
			},
			NodeCount:            state.NodeCount,
			HighAvailability:     pools.PoolHighAvailability{Mode: pools.PoolHighAvailabilityMode(state.HighAvailabilityMode)},
			ScheduledMaintenance: pools.SystemScheduledMaintenanceProperties{},
		},
	}

	if err := horizondbclient.From(metadata.Client).PoolsClient.CreateOrReplaceThenPoll(ctx, id, payload); err != nil {
		return fmt.Errorf("creating or replacing %s: %+v", id, err)
	}

	return nil
}

func updateHorizondbClusterPool(ctx context.Context, metadata sdk.ResourceMetaData, clusterId clusters.ClusterId, state HorizondbClusterPool) error {
	id := pools.NewPoolID(clusterId.SubscriptionId, clusterId.ResourceGroupName, clusterId.ClusterName, state.Name)

	client := horizondbclient.From(metadata.Client).PoolsClient
	existing, err := client.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}
	if existing.Model == nil || existing.Model.Properties == nil {
		return fmt.Errorf("retrieving %s: pool properties are missing", id)
	}

	props := existing.Model.Properties
	payload := pools.Pool{
		Properties: &pools.PoolProperties{
			ComputeModel:     props.ComputeModel,
			HighAvailability: props.HighAvailability,
			NodeCount:        props.NodeCount,
			// ParameterGroup.SyncStatus is read-only and cannot be sent in the update payload.
			ParameterGroup: &pools.PoolParameterGroupReference{
				ApplyMethod:              props.ParameterGroup.ApplyMethod,
				ParameterGroupResourceId: props.ParameterGroup.ParameterGroupResourceId,
			},
			ScheduledMaintenance: props.ScheduledMaintenance,
		},
	}

	// Compute is in separate change group and cannot be updated with HA/node count.
	if metadata.ResourceData.HasChange("read_write_pool.0.compute") {
		compute := state.Compute[0]
		payload.Properties.ComputeModel = pools.PoolComputeModel{
			Type:              pools.PoolComputeModelTypeProvisioned,
			ComputeProcessor:  pools.ComputeProcessorType(compute.Processor),
			ComputeGeneration: compute.Generation,
			VCores:            compute.VCores,
		}
		if err := client.CreateOrReplaceThenPoll(ctx, id, payload); err != nil {
			return fmt.Errorf("updating compute for %s: %+v", id, err)
		}
	}

	if metadata.ResourceData.HasChange("read_write_pool.0.high_availability_mode") {
		payload.Properties.HighAvailability.Mode = pools.PoolHighAvailabilityMode(state.HighAvailabilityMode)
	}

	if metadata.ResourceData.HasChange("read_write_pool.0.node_count") {
		payload.Properties.NodeCount = state.NodeCount
	}

	if err := client.CreateOrReplaceThenPoll(ctx, id, payload); err != nil {
		return fmt.Errorf("updating %s: %+v", id, err)
	}
	return nil
}

func createHorizondbClusterPasswordAuthentication(ctx context.Context, metadata sdk.ResourceMetaData, id clusters.ClusterId, state HorizondbClusterResourceModel) error {
	woPassword, err := pluginsdk.GetWriteOnly(metadata.ResourceData, "administrator_password_wo", cty.String)
	if err != nil {
		return err
	}

	properties := passwordauthentications.PasswordAuthenticationProperties{
		State:                      passwordauthentications.AuthenticationStateEnabled,
		AdministratorLogin:         pointer.To(state.AdministratorLogin),
		AdministratorLoginPassword: pointer.To(state.AdministratorPassword),
	}

	if !woPassword.IsNull() {
		properties.AdministratorLoginPassword = pointer.To(woPassword.AsString())
	}

	authenticationId := passwordauthentications.NewClusterID(id.SubscriptionId, id.ResourceGroupName, id.ClusterName)

	payload := passwordauthentications.PasswordAuthentication{Properties: &properties}

	if err := horizondbclient.From(metadata.Client).PasswordAuthenticationsClient.CreateOrReplaceThenPoll(ctx, authenticationId, payload); err != nil {
		return fmt.Errorf("configuring password authentication for %s: %+v", id, err)
	}
	return nil
}

func readHorizondbClusterAdministratorLogin(ctx context.Context, client *passwordauthentications.PasswordAuthenticationsClient, id clusters.ClusterId) (string, error) {
	authenticationId := passwordauthentications.NewClusterID(id.SubscriptionId, id.ResourceGroupName, id.ClusterName)

	resp, err := client.Get(ctx, authenticationId)
	if err != nil {
		return "", fmt.Errorf("retrieving password authentication for %s: %+v", id, err)
	}

	if resp.Model == nil || resp.Model.Properties == nil {
		return "", fmt.Errorf("retrieving password authentication for %s: properties are missing", id)
	}
	return pointer.From(resp.Model.Properties.AdministratorLogin), nil
}
