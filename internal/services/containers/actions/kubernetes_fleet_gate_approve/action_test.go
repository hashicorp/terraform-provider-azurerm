// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetes_fleet_gate_approve

import (
	"testing"

	"github.com/hashicorp/go-azure-sdk/resource-manager/containerservice/2026-06-01/gates"
)

// Approvals advance a rollout, so unexpected types and states must never trigger one.
func TestGateNeedsApproval(t *testing.T) {
	cases := []struct {
		name        string
		gateType    gates.GateType
		state       gates.GateState
		wantApprove bool
		wantError   bool
	}{
		{"pending", gates.GateTypeApproval, gates.GateStatePending, true, false},
		{"completed", gates.GateTypeApproval, gates.GateStateCompleted, false, false},
		{"skipped", gates.GateTypeApproval, gates.GateStateSkipped, false, true},
		{"unknown state", gates.GateTypeApproval, gates.GateState("Unknown"), false, true},
		{"unknown type", gates.GateType("Unknown"), gates.GateStatePending, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			approve, err := gateNeedsApproval(tc.gateType, tc.state)
			if approve != tc.wantApprove || (err != nil) != tc.wantError {
				t.Fatalf("got approval=%t, error=%v", approve, err)
			}
		})
	}
}
