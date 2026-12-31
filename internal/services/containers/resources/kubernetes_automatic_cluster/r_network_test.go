// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_automatic_cluster

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-07-01/managedclusters"
)

func TestKubernetesAutomaticClusterNetwork(t *testing.T) {
	if got := expandKubernetesAutomaticClusterNetwork(nil); got != nil {
		t.Fatalf("expected no network profile to be sent when `network` is omitted, got %+v", got)
	}

	if got := flattenKubernetesAutomaticClusterNetwork(nil); len(got) != 0 {
		t.Fatalf("expected an empty `network` for a nil profile, got %+v", got)
	}

	input := []NetworkModel{{DNSServiceIP: "172.16.0.10", ServiceCIDR: "172.16.0.0/16"}}
	profile := expandKubernetesAutomaticClusterNetwork(input)

	// only the configured fields should be sent, so that AKS Automatic keeps control of the rest
	payload, err := json.Marshal(profile)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"dnsServiceIP":"172.16.0.10","serviceCidr":"172.16.0.0/16"}`; string(payload) != want {
		t.Fatalf("expected payload %s, got %s", want, payload)
	}

	var response managedclusters.ContainerServiceNetworkProfile
	if err := json.Unmarshal(payload, &response); err != nil {
		t.Fatal(err)
	}
	if got := flattenKubernetesAutomaticClusterNetwork(&response); !reflect.DeepEqual(got, input) {
		t.Fatalf("expected %+v, got %+v", input, got)
	}
}
