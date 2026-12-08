// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package redhat_hcp_openshift_node_pool

func (r Resource) ModelObject() any {
	return &RedHatHcpOpenShiftNodePoolModel{}
}

type RedHatHcpOpenShiftNodePoolModel struct {
	Name                    string                            `tfschema:"name"`
	ClusterId               string                            `tfschema:"hcp_openshift_cluster_id"`
	Platform                []HcpOpenShiftNodePoolPlatform    `tfschema:"platform"`
	AutoRepair              bool                              `tfschema:"auto_repair"`
	Replicas                int64                             `tfschema:"replicas"`
	NodeDrainTimeoutMinutes int64                             `tfschema:"node_drain_timeout_minutes"`
	AutoScaling             []HcpOpenShiftNodePoolAutoscaling `tfschema:"auto_scaling"`
	Version                 []HcpOpenShiftNodePoolVersion     `tfschema:"version"`
	Labels                  map[string]string                 `tfschema:"labels"`
	Taints                  []HcpOpenShiftNodePoolTaint       `tfschema:"taints"`
	Tags                    map[string]string                 `tfschema:"tags"`
}

type HcpOpenShiftNodePoolPlatform struct {
	VMSize                 string                       `tfschema:"vm_size"`
	EnableEncryptionAtHost bool                         `tfschema:"enable_encryption_at_host"`
	OsDisk                 []HcpOpenShiftNodePoolOsDisk `tfschema:"os_disk"`
	SubnetId               string                       `tfschema:"subnet_id"`
	AvailabilityZone       string                       `tfschema:"availability_zone"`
}

type HcpOpenShiftNodePoolAutoscaling struct {
	Min int64 `tfschema:"min"`
	Max int64 `tfschema:"max"`
}

type HcpOpenShiftNodePoolVersion struct {
	Id           string `tfschema:"id"`
	ChannelGroup string `tfschema:"channel_group"`
}

type HcpOpenShiftNodePoolOsDisk struct {
	SizeGb                 int64  `tfschema:"size_gb"`
	DiskStorageAccountType string `tfschema:"disk_storage_account_type"`
	DiskType               string `tfschema:"disk_type"`
	EncryptionSetId        string `tfschema:"encryption_set_id"`
}

type HcpOpenShiftNodePoolTaint struct {
	Key    string `tfschema:"key"`
	Value  string `tfschema:"value"`
	Effect string `tfschema:"effect"`
}
