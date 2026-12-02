// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package parse

import (
	"testing"
)

// This test exists because a Role Definition ID whose resource ID part lacks the
// "roleDefinitions/" segment (for example a bare UUID, as shown in the Azure Portal)
// caused an index out of range panic instead of a parse error.
func TestRoleDefinitionIdMissingRoleDefinitionsSegment(t *testing.T) {
	input := "12345678-1234-1234-1234-1234567890ab|/providers/Microsoft.Management/managementGroups/example"

	result, err := RoleDefinitionId(input)
	if err == nil {
		t.Fatalf("expected an error parsing %q, got result %+v", input, result)
	}
}
