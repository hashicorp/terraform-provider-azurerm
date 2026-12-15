// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package parse

import (
	"testing"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
)

var _ resourceids.ResourceId = &ApplicationGatewayBackendAddressPoolId{}

func TestSegmentsForApplicationGatewayBackendAddressPoolId(t *testing.T) {
	segments := ApplicationGatewayBackendAddressPoolId{}.Segments()
	if len(segments) == 0 {
		t.Fatalf("ApplicationGatewayBackendAddressPoolId has no segments")
	}

	uniqueNames := make(map[string]struct{}, 0)
	for _, segment := range segments {
		uniqueNames[segment.Name] = struct{}{}
	}
	if len(uniqueNames) != len(segments) {
		t.Fatalf("Expected the Segments to be unique but got %d unique segments and %d total segments", len(uniqueNames), len(segments))
	}
}
